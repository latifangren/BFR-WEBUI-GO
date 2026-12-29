package scrcpy

import (
	"encoding/binary"
	"fmt"
	"io"
	"log"
	"net"
	"os/exec"
	"sync"
	"time"

	"bfr-webui-go/internal/config"
	"github.com/gorilla/websocket"
)

const (
	headerReadTimeout = 5 * time.Second
	dialMaxAttempts   = 25
	dialTimeout       = 250 * time.Millisecond
	dialRetryDelay    = 150 * time.Millisecond
	idleStopDelay     = 15 * time.Second
)

type cleanupSnapshot struct {
	conn             net.Conn
	clients          []*WSClient
	proc             *serverProcess
	needPowerRestore bool
	reason           string
}

// Hub manages the scrcpy-server background process, TCP streaming, and WebSocket clients.
//
// Locking order (strictly acyclic):
//  1. startMu   - serializes Start / StartAndRegister calls
//  2. controlMu - serializes TCP control/command writes
//  3. mu        - leaf lock protecting state fields only (NEVER held during I/O, sleep, or process ops)
type Hub struct {
	startMu   sync.Mutex
	controlMu sync.Mutex
	mu        sync.Mutex

	serverProc  *serverProcess
	tcpConn     net.Conn
	clients     map[*WSClient]bool
	cfg         ScrcpyConfig
	isRunning   bool
	screenOff   bool
	width       int
	height      int
	videoWidth  int
	videoHeight int
	lastConfig  []byte // Cached SPS/PPS config packet for instant joining clients
	stopChan    chan struct{}
	idleTimer   *time.Timer
	sessionID   uint64

	// Unexported hooks for deterministic unit tests (nil/empty in production).
	serverAddr string
	launchFn   func(cfg ScrcpyConfig) (*serverProcess, error)
}

var (
	globalHub *Hub
	hubOnce   sync.Once
)

// GetHub returns the singleton Hub instance.
func GetHub() *Hub {
	hubOnce.Do(func() {
		globalHub = &Hub{
			clients: make(map[*WSClient]bool),
		}
	})
	return globalHub
}

func (h *Hub) targetAddr() string {
	if h.serverAddr != "" {
		return h.serverAddr
	}
	return fmt.Sprintf("127.0.0.1:%d", ScrcpyServerPort)
}

func (h *Hub) launchServer(cfg ScrcpyConfig) (*serverProcess, error) {
	if h.launchFn != nil {
		return h.launchFn(cfg)
	}
	jarPath, err := FindJar()
	if err != nil {
		return nil, err
	}
	return startServerProcess(jarPath, cfg)
}

// Start launches scrcpy-server if not running, or restarts it if core stream configuration changed.
func (h *Hub) Start(cfg ScrcpyConfig) error {
	h.startMu.Lock()
	defer h.startMu.Unlock()
	_, err := h.ensureRunningLocked(cfg)
	return err
}

// StartAndRegister atomically ensures the hub is running and registers ws under the same
// state check, eliminating the race gap where readLoop could exit between Start and RegisterClient.
// Returns reused=true when joining an already-running compatible session.
func (h *Hub) StartAndRegister(cfg ScrcpyConfig, ws *websocket.Conn) (*WSClient, int, int, int, int, []byte, bool, error) {
	h.startMu.Lock()
	defer h.startMu.Unlock()

	for attempt := 0; attempt < 2; attempt++ {
		reused, err := h.ensureRunningLocked(cfg)
		if err != nil {
			return nil, 0, 0, 0, 0, nil, false, err
		}

		h.mu.Lock()
		if !h.isRunning {
			h.mu.Unlock()
			continue
		}
		client, w, ht, vw, vh, lastCfg := h.registerClientLocked(ws)
		h.mu.Unlock()

		return client, w, ht, vw, vh, lastCfg, reused, nil
	}

	return nil, 0, 0, 0, 0, nil, false, fmt.Errorf("scrcpy server exited before client registration completed")
}

// ensureRunningLocked must be called with h.startMu held.
func (h *Hub) ensureRunningLocked(cfg ScrcpyConfig) (bool, error) {
	h.mu.Lock()
	if h.idleTimer != nil {
		h.idleTimer.Stop()
		h.idleTimer = nil
	}

	if h.isRunning {
		if h.cfg.DisplayID == cfg.DisplayID &&
			h.cfg.MaxSize == cfg.MaxSize &&
			h.cfg.BitRate == cfg.BitRate &&
			h.cfg.MaxFps == cfg.MaxFps {
			if cfg.TurnScreenOff != h.cfg.TurnScreenOff {
				off := cfg.TurnScreenOff
				h.cfg.TurnScreenOff = off
				sid := h.sessionID
				go func() {
					if h.setScreenPowerForSession(sid, !off) == nil {
						h.mu.Lock()
						if h.sessionID == sid && h.isRunning {
							h.screenOff = off
						}
						h.mu.Unlock()
					}
				}()
			}
			// Keep StayAwake synced on reuse instead of forcing a server restart:
			// neither buildServerCmd nor ScrcpyForAndroid-mod currently accepts a
			// stay-awake flag or command, so restarting would drop active clients
			// for no behavioral change.
			if cfg.StayAwake != h.cfg.StayAwake {
				h.cfg.StayAwake = cfg.StayAwake
			}
			h.mu.Unlock()
			return true, nil
		}

		// Config changed: stop old session and notify existing clients instead of hanging them.
		log.Printf("[Scrcpy Hub] Config changed (display %d->%d, size %d->%d), restarting server",
			h.cfg.DisplayID, cfg.DisplayID, h.cfg.MaxSize, cfg.MaxSize)
		snap := h.cleanupLocked("replaced")
		h.mu.Unlock()
		h.performCleanup(snap)
	} else {
		h.mu.Unlock()
	}

	proc, err := h.launchServer(cfg)
	if err != nil {
		return false, fmt.Errorf("failed to start scrcpy-server: %w", err)
	}

	conn, err := h.dialWithRetry(proc)
	if err != nil {
		stopServerProcess(proc)
		return false, err
	}

	header := make([]byte, 16)
	_ = conn.SetReadDeadline(time.Now().Add(headerReadTimeout))
	if _, err := io.ReadFull(conn, header); err != nil {
		_ = conn.Close()
		stopServerProcess(proc)
		return false, fmt.Errorf("failed to read 16-byte video header: %w", err)
	}
	// Clear read deadline so static Android screens stay connected without timing out.
	_ = conn.SetReadDeadline(time.Time{})

	width := int(binary.BigEndian.Uint32(header[0:4]))
	height := int(binary.BigEndian.Uint32(header[4:8]))
	videoWidth := int(binary.BigEndian.Uint32(header[8:12]))
	videoHeight := int(binary.BigEndian.Uint32(header[12:16]))
	if width == 0 && height == 0 && videoWidth == 0 && videoHeight == 0 {
		_ = conn.Close()
		stopServerProcess(proc)
		return false, fmt.Errorf("invalid 16-byte video header: all dimensions zero")
	}

	log.Printf("[Scrcpy Hub] Connected to server! Physical: %dx%d, Video: %dx%d",
		width, height, videoWidth, videoHeight)

	h.mu.Lock()
	if h.idleTimer != nil {
		h.idleTimer.Stop()
		h.idleTimer = nil
	}
	h.cfg = cfg
	h.tcpConn = conn
	h.serverProc = proc
	h.width = width
	h.height = height
	h.videoWidth = videoWidth
	h.videoHeight = videoHeight
	h.lastConfig = nil
	h.isRunning = true
	h.stopChan = make(chan struct{})
	h.sessionID++
	sid := h.sessionID
	stopChan := h.stopChan

	if cfg.TurnScreenOff {
		go func() {
			time.Sleep(300 * time.Millisecond)
			if h.setScreenPowerForSession(sid, false) == nil {
				h.mu.Lock()
				if h.sessionID == sid && h.isRunning {
					h.screenOff = true
				}
				h.mu.Unlock()
			}
		}()
	} else {
		h.screenOff = false
		go func() {
			_ = h.setScreenPowerForSession(sid, true)
		}()
	}
	h.mu.Unlock()

	if proc != nil {
		go func() {
			select {
			case <-proc.done:
				h.stopSession(sid, "stopped")
			case <-stopChan:
			}
		}()
	}

	go h.readLoop(conn, stopChan, sid)
	return false, nil
}

func (h *Hub) dialWithRetry(proc *serverProcess) (net.Conn, error) {
	addr := h.targetAddr()
	var lastErr error
	for i := 0; i < dialMaxAttempts; i++ {
		if proc != nil {
			select {
			case <-proc.done:
				return nil, fmt.Errorf("scrcpy-server exited before accepting TCP connection")
			default:
			}
		}
		conn, err := net.DialTimeout("tcp", addr, dialTimeout)
		if err == nil {
			return conn, nil
		}
		lastErr = err
		time.Sleep(dialRetryDelay)
	}
	return nil, fmt.Errorf("failed to connect to scrcpy-server at %s after %d attempts: %v", addr, dialMaxAttempts, lastErr)
}

func (h *Hub) readLoop(conn net.Conn, stopChan chan struct{}, sid uint64) {
	defer func() {
		h.mu.Lock()
		var snap cleanupSnapshot
		shouldClean := h.tcpConn == conn && h.sessionID == sid
		if shouldClean {
			snap = h.cleanupLocked("stopped")
		}
		h.mu.Unlock()
		if shouldClean {
			h.performCleanup(snap)
		}
	}()

	sizeBuf := make([]byte, 4)

	for {
		select {
		case <-stopChan:
			return
		default:
		}

		if _, err := io.ReadFull(conn, sizeBuf); err != nil {
			if err != io.EOF {
				log.Printf("[Scrcpy Hub] readLoop size error: %v", err)
			}
			return
		}

		packetSize := binary.BigEndian.Uint32(sizeBuf)
		if packetSize == 0 || packetSize > maxScrcpyPacketSize {
			log.Printf("[Scrcpy Hub] Invalid packet size: %d", packetSize)
			return
		}

		payload := make([]byte, packetSize)
		if _, err := io.ReadFull(conn, payload); err != nil {
			log.Printf("[Scrcpy Hub] readLoop payload error: %v", err)
			return
		}

		packetType := payload[0]
		if packetType != PacketTypeVideo || len(payload) < 10 {
			continue
		}

		// VideoPacket format (9-byte header after type byte):
		// [1]: flag (2=Config/SPS/PPS, 1=Key, 0=Delta)
		// [2..9]: PTS (uint64 big-endian)
		// [10..]: NAL bytes
		flag := payload[1]
		pts := binary.BigEndian.Uint64(payload[2:10])
		nalData := payload[10:]

		wsMsg := videoWSMessage(flag, pts, nalData)

		h.mu.Lock()
		if h.sessionID != sid {
			h.mu.Unlock()
			return
		}
		if flag == VideoFlagConfig {
			cfgCopy := make([]byte, len(wsMsg))
			copy(cfgCopy, wsMsg)
			h.lastConfig = cfgCopy
		}
		clients := make([]*WSClient, 0, len(h.clients))
		for c := range h.clients {
			clients = append(clients, c)
		}
		h.mu.Unlock()

		for _, c := range clients {
			c.Send(websocket.BinaryMessage, wsMsg)
		}
	}
}

// RegisterClient adds a WebSocket client to the Hub, starts its writePump,
// and returns the current stream dimensions and cached SPS/PPS config packet.
func (h *Hub) RegisterClient(ws *websocket.Conn) (*WSClient, int, int, int, int, []byte) {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.registerClientLocked(ws)
}

func (h *Hub) registerClientLocked(ws *websocket.Conn) (*WSClient, int, int, int, int, []byte) {
	if h.idleTimer != nil {
		h.idleTimer.Stop()
		h.idleTimer = nil
	}
	client := NewWSClient(h, ws)
	client.pumpRunning.Store(true)
	h.clients[client] = true
	go client.writePump()

	var cfgCopy []byte
	if len(h.lastConfig) > 0 {
		cfgCopy = make([]byte, len(h.lastConfig))
		copy(cfgCopy, h.lastConfig)
	}
	return client, h.width, h.height, h.videoWidth, h.videoHeight, cfgCopy
}

// UnregisterClient removes a WebSocket client from the Hub and schedules idle server shutdown.
func (h *Hub) UnregisterClient(client *WSClient) {
	h.mu.Lock()
	if _, exists := h.clients[client]; exists {
		delete(h.clients, client)
	}
	remaining := len(h.clients)
	sid := h.sessionID
	if remaining == 0 && h.isRunning {
		if h.idleTimer != nil {
			h.idleTimer.Stop()
		}
		h.idleTimer = time.AfterFunc(idleStopDelay, func() {
			h.mu.Lock()
			var snap cleanupSnapshot
			shouldStop := len(h.clients) == 0 && h.isRunning && h.sessionID == sid
			if shouldStop {
				log.Printf("[Scrcpy Hub] Idle timeout reached, stopping scrcpy-server")
				snap = h.cleanupLocked("idle")
			}
			h.mu.Unlock()
			if shouldStop {
				h.performCleanup(snap)
			}
		})
	}
	h.mu.Unlock()

	client.Close()
}

// stopSession cleans up only if sessionID still matches sid.
func (h *Hub) stopSession(sid uint64, reason string) {
	h.mu.Lock()
	if !h.isRunning || h.sessionID != sid {
		h.mu.Unlock()
		return
	}
	snap := h.cleanupLocked(reason)
	h.mu.Unlock()
	h.performCleanup(snap)
}

// cleanupLocked clears hub state and returns a snapshot of resources to tear down
// after releasing h.mu. Must be called with h.mu held.
func (h *Hub) cleanupLocked(reason string) cleanupSnapshot {
	if reason == "" {
		reason = "stopped"
	}
	snap := cleanupSnapshot{
		conn:             h.tcpConn,
		proc:             h.serverProc,
		needPowerRestore: (h.cfg.TurnScreenOff || h.screenOff) && h.tcpConn != nil,
		reason:           reason,
	}
	if len(h.clients) > 0 {
		snap.clients = make([]*WSClient, 0, len(h.clients))
		for c := range h.clients {
			snap.clients = append(snap.clients, c)
		}
		h.clients = make(map[*WSClient]bool)
	}

	h.isRunning = false
	h.screenOff = false
	h.lastConfig = nil
	h.tcpConn = nil
	h.serverProc = nil
	h.sessionID++

	if h.idleTimer != nil {
		h.idleTimer.Stop()
		h.idleTimer = nil
	}
	if h.stopChan != nil {
		close(h.stopChan)
		h.stopChan = nil
	}

	return snap
}

// performCleanup tears down snapshot resources WITHOUT holding h.mu.
func (h *Hub) performCleanup(snap cleanupSnapshot) {
	if snap.needPowerRestore && snap.conn != nil {
		h.controlMu.Lock()
		_ = writeControlPacket(snap.conn, screenPowerPacket(true))
		h.controlMu.Unlock()
		time.Sleep(100 * time.Millisecond)
	}
	if snap.conn != nil {
		_ = snap.conn.Close()
	}
	if snap.proc != nil {
		stopServerProcess(snap.proc)
	}

	statusMsg := cleanupReasonText(snap.reason)
	for _, c := range snap.clients {
		c.CloseWithStatus(snap.reason, statusMsg)
	}
}

func cleanupReasonText(reason string) string {
	switch reason {
	case "replaced":
		return "Stream restarted with new configuration"
	case "idle":
		return "Stream stopped after idle timeout"
	case "error":
		return "Stream stopped due to an error"
	default:
		return "Stream stopped"
	}
}

// SendControlPacket safely transmits a control packet (Type 2) to scrcpy-server.
func (h *Hub) SendControlPacket(data []byte) error {
	h.controlMu.Lock()
	defer h.controlMu.Unlock()

	h.mu.Lock()
	conn := h.tcpConn
	running := h.isRunning
	h.mu.Unlock()

	if !running || conn == nil {
		return fmt.Errorf("scrcpy hub not running")
	}

	return writeControlPacket(conn, data)
}

// RequestKeyFrame asks scrcpy-server to emit a fresh IDR keyframe immediately.
func (h *Hub) RequestKeyFrame() error {
	h.controlMu.Lock()
	defer h.controlMu.Unlock()

	h.mu.Lock()
	conn := h.tcpConn
	running := h.isRunning
	h.mu.Unlock()

	if !running || conn == nil {
		return fmt.Errorf("scrcpy hub not running")
	}

	return writeCommandPacket(conn, CmdVideoNewKeyFrame, nil)
}

// SetScreenPower toggles physical screen power via SurfaceControl (custom command 99).
func (h *Hub) SetScreenPower(on bool) error {
	h.controlMu.Lock()
	defer h.controlMu.Unlock()

	h.mu.Lock()
	conn := h.tcpConn
	running := h.isRunning
	sid := h.sessionID
	h.mu.Unlock()

	if !running || conn == nil {
		return fmt.Errorf("scrcpy hub not running")
	}

	err := writeControlPacket(conn, screenPowerPacket(on))
	if err == nil {
		h.mu.Lock()
		if h.sessionID == sid && h.isRunning {
			h.screenOff = !on
		}
		h.mu.Unlock()
	}
	return err
}

func (h *Hub) setScreenPowerForSession(sid uint64, on bool) error {
	h.controlMu.Lock()
	defer h.controlMu.Unlock()

	h.mu.Lock()
	if !h.isRunning || h.sessionID != sid || h.tcpConn == nil {
		h.mu.Unlock()
		return fmt.Errorf("scrcpy session %d is no longer active", sid)
	}
	conn := h.tcpConn
	h.mu.Unlock()

	return writeControlPacket(conn, screenPowerPacket(on))
}

// SendKey sends an Android keycode packet.
func (h *Hub) SendKey(keycode int) error {
	return h.SendControlPacket(keyPacket(keycode))
}

// SendTouch sends an Android touch event packet.
func (h *Hub) SendTouch(action, x, y, pointerId int) error {
	return h.SendControlPacket(touchPacket(action, x, y, pointerId))
}

// InjectTouch sends a touch action (or falls back to shell input).
func (h *Hub) InjectTouch(action string, x, y, x2, y2, dur int) {
	switch action {
	case "down":
		_ = h.SendTouch(ActionDown, x, y, 0)
	case "move":
		_ = h.SendTouch(ActionMove, x, y, 0)
	case "up":
		_ = h.SendTouch(ActionUp, x, y, 0)
	case "cancel":
		_ = h.SendTouch(ActionCancel, x, y, 0)
	case "tap", "click":
		if err := h.SendTouch(ActionDown, x, y, 0); err == nil {
			time.Sleep(20 * time.Millisecond)
			_ = h.SendTouch(ActionUp, x, y, 0)
		} else {
			_ = exec.Command(config.SUBin, "-c", fmt.Sprintf("input tap %d %d", x, y)).Run()
		}
	case "swipe":
		if dur <= 0 {
			dur = 200
		}
		if err := h.SendTouch(ActionDown, x, y, 0); err == nil {
			steps := 8
			for i := 1; i <= steps; i++ {
				cx := x + (x2-x)*i/steps
				cy := y + (y2-y)*i/steps
				time.Sleep(time.Duration(dur/steps) * time.Millisecond)
				_ = h.SendTouch(ActionMove, cx, cy, 0)
			}
			_ = h.SendTouch(ActionUp, x2, y2, 0)
		} else {
			_ = exec.Command(config.SUBin, "-c", fmt.Sprintf("input swipe %d %d %d %d %d", x, y, x2, y2, dur)).Run()
		}
	}
}

// InjectKey maps named key actions to Android keycodes and sends them via the hub.
func (h *Hub) InjectKey(action string, keycode int) {
	if keycode > 0 {
		_ = h.SendKey(keycode)
		return
	}
	switch action {
	case "back":
		_ = h.SendKey(4)
	case "home":
		_ = h.SendKey(3)
	case "recents", "app_switch":
		_ = h.SendKey(187)
	case "power":
		_ = h.SendKey(26)
	case "vol_up":
		_ = h.SendKey(24)
	case "vol_down":
		_ = h.SendKey(25)
	case "enter":
		_ = h.SendKey(66)
	case "tab":
		_ = h.SendKey(61)
	case "delete", "backspace":
		_ = h.SendKey(67)
	case "wake":
		_ = h.SendKey(224)
	case "sleep":
		_ = h.SendKey(223)
	}
}
