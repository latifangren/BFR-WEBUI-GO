package scrcpy

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func newTestHub(addr string) *Hub {
	return &Hub{
		clients:    make(map[*WSClient]bool),
		serverAddr: addr,
		launchFn: func(cfg ScrcpyConfig) (*serverProcess, error) {
			return nil, nil
		},
	}
}

func TestHub_HeaderTimeoutDoesNotDeadlockMu(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer ln.Close()

	// Accept connection and intentionally send nothing to trigger header read timeout.
	accepted := make(chan net.Conn, 1)
	go func() {
		conn, err := ln.Accept()
		if err == nil {
			accepted <- conn
		}
	}()

	hub := newTestHub(ln.Addr().String())
	errCh := make(chan error, 1)
	go func() {
		errCh <- hub.Start(DefaultConfig())
	}()

	conn := <-accepted
	defer conn.Close()

	// While Start is blocked waiting on the 16-byte header, h.mu MUST remain free.
	muAcquired := make(chan bool, 1)
	go func() {
		hub.mu.Lock()
		running := hub.isRunning
		hub.mu.Unlock()
		muAcquired <- running
	}()

	select {
	case running := <-muAcquired:
		if running {
			t.Fatal("expected hub.isRunning to be false while waiting for 16-byte header")
		}
	case <-time.After(500 * time.Millisecond):
		t.Fatal("h.mu appears to be held while waiting for 16-byte header")
	}

	// Wait for Start to fail with header timeout error.
	select {
	case err := <-errCh:
		if err == nil {
			t.Fatal("expected Start to fail on missing header")
		}
	case <-time.After(headerReadTimeout + 2*time.Second):
		t.Fatal("Start did not respect header read timeout")
	}
}

func TestHub_CleanupClosesClientsAndSendsStatus(t *testing.T) {
	received := make(chan string, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		up := websocket.Upgrader{}
		conn, err := up.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer conn.Close()

		hub := newTestHub("")
		client, _, _, _, _, _ := hub.RegisterClient(conn)

		// Simulate active hub state and clean up with "replaced".
		hub.mu.Lock()
		hub.isRunning = true
		snap := hub.cleanupLocked("replaced")
		hub.mu.Unlock()
		hub.performCleanup(snap)

		// Sending immediately after cleanup must fail.
		if client.Send(websocket.TextMessage, []byte("late")) {
			t.Error("expected Send() after cleanup to return false")
		}
		time.Sleep(100 * time.Millisecond)
	}))
	defer srv.Close()

	wsURL := "ws" + strings.TrimPrefix(srv.URL, "http")
	wsConn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("ws dial: %v", err)
	}
	defer wsConn.Close()

	_ = wsConn.SetReadDeadline(time.Now().Add(2 * time.Second))
	_, data, err := wsConn.ReadMessage()
	if err != nil {
		t.Fatalf("expected status message before close, got err: %v", err)
	}
	received <- string(data)

	var status map[string]string
	if err := json.Unmarshal([]byte(<-received), &status); err != nil {
		t.Fatalf("invalid status JSON: %v", err)
	}
	if status["type"] != "status" || status["state"] != "replaced" {
		t.Fatalf("unexpected status payload: %+v", status)
	}
}

func TestHub_StartAndRegister_SecondClientGetsKeyFrameRequest(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer ln.Close()

	cmdCh := make(chan []byte, 4)
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer conn.Close()

		// Send 16-byte video header (1080x2400 physical, 540x1200 video).
		header := make([]byte, 16)
		binary.BigEndian.PutUint32(header[0:4], 1080)
		binary.BigEndian.PutUint32(header[4:8], 2400)
		binary.BigEndian.PutUint32(header[8:12], 540)
		binary.BigEndian.PutUint32(header[12:16], 1200)
		_, _ = conn.Write(header)

		// Send a config packet (SPS/PPS).
		cfgPayload := make([]byte, 14)
		cfgPayload[0] = PacketTypeVideo
		cfgPayload[1] = VideoFlagConfig
		binary.BigEndian.PutUint64(cfgPayload[2:10], 0)
		copy(cfgPayload[10:], []byte{0x00, 0x00, 0x00, 0x01})
		_, _ = conn.Write(framePacket(PacketTypeVideo, cfgPayload[1:]))

		// Read incoming control/command packets from the hub.
		sizeBuf := make([]byte, 4)
		for {
			if _, err := io.ReadFull(conn, sizeBuf); err != nil {
				return
			}
			n := binary.BigEndian.Uint32(sizeBuf)
			body := make([]byte, n)
			if _, err := io.ReadFull(conn, body); err != nil {
				return
			}
			pkt := make([]byte, 4+n)
			copy(pkt[0:4], sizeBuf)
			copy(pkt[4:], body)
			cmdCh <- pkt
		}
	}()

	hub := newTestHub(ln.Addr().String())
	cfg := DefaultConfig()

	c1, w, h, vw, vh, _, reused, err := hub.StartAndRegister(cfg, nil)
	if err != nil {
		t.Fatalf("first StartAndRegister failed: %v", err)
	}
	defer c1.Close()
	if reused {
		t.Fatal("expected first StartAndRegister reused=false")
	}
	if w != 1080 || h != 2400 || vw != 540 || vh != 1200 {
		t.Fatalf("unexpected dimensions: %dx%d video %dx%d", w, h, vw, vh)
	}

	// Wait briefly for cached config packet to be parsed by readLoop.
	deadline := time.Now().Add(1 * time.Second)
	for time.Now().Before(deadline) {
		hub.mu.Lock()
		hasCfg := len(hub.lastConfig) > 0
		hub.mu.Unlock()
		if hasCfg {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}

	c2, _, _, _, _, lastCfg, reused2, err := hub.StartAndRegister(cfg, nil)
	if err != nil {
		t.Fatalf("second StartAndRegister failed: %v", err)
	}
	defer c2.Close()
	if !reused2 {
		t.Fatal("expected second StartAndRegister reused=true")
	}
	if len(lastCfg) == 0 || lastCfg[0] != VideoFlagConfig {
		t.Fatalf("expected cached config packet for second client, got %v", lastCfg)
	}

	if err := hub.RequestKeyFrame(); err != nil {
		t.Fatalf("RequestKeyFrame failed: %v", err)
	}

	wantKeyFrame := []byte{0, 0, 0, 2, 3, 1}
	found := false
	timeout := time.After(2 * time.Second)
	for !found {
		select {
		case pkt := <-cmdCh:
			if bytes.Equal(pkt, wantKeyFrame) {
				found = true
			}
		case <-timeout:
			t.Fatal("did not observe VIDEO_NEW_KEY_FRAME command packet")
		}
	}

	hub.mu.Lock()
	snap := hub.cleanupLocked("stopped")
	hub.mu.Unlock()
	hub.performCleanup(snap)
}

func TestHub_ControlWriteNoLockInversionWithCleanup(t *testing.T) {
	serverConn, clientConn := net.Pipe()
	defer serverConn.Close()

	// Drain serverConn in background so writes complete.
	go func() {
		_, _ = io.Copy(io.Discard, serverConn)
	}()

	hub := newTestHub("")
	hub.mu.Lock()
	hub.tcpConn = clientConn
	hub.isRunning = true
	hub.cfg.TurnScreenOff = true
	hub.screenOff = true
	hub.mu.Unlock()

	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		for i := 0; i < 50; i++ {
			_ = hub.SendControlPacket(keyPacket(4))
		}
	}()

	go func() {
		defer wg.Done()
		time.Sleep(5 * time.Millisecond)
		hub.mu.Lock()
		snap := hub.cleanupLocked("stopped")
		hub.mu.Unlock()
		hub.performCleanup(snap)
	}()

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("possible deadlock/lock inversion between SendControlPacket and cleanup")
	}
}

func TestHub_ReuseSyncsStayAwakeWithoutRestart(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer ln.Close()

	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer conn.Close()

		header := make([]byte, 16)
		binary.BigEndian.PutUint32(header[0:4], 1080)
		binary.BigEndian.PutUint32(header[4:8], 2400)
		binary.BigEndian.PutUint32(header[8:12], 540)
		binary.BigEndian.PutUint32(header[12:16], 1200)
		_, _ = conn.Write(header)
		_, _ = io.Copy(io.Discard, conn)
	}()

	var launches int
	hub := &Hub{
		clients:    make(map[*WSClient]bool),
		serverAddr: ln.Addr().String(),
		launchFn: func(cfg ScrcpyConfig) (*serverProcess, error) {
			launches++
			return nil, nil
		},
	}

	cfg := DefaultConfig()
	cfg.StayAwake = true
	c1, _, _, _, _, _, reused1, err := hub.StartAndRegister(cfg, nil)
	if err != nil {
		t.Fatalf("first StartAndRegister failed: %v", err)
	}
	defer c1.Close()
	if reused1 {
		t.Fatal("expected first StartAndRegister reused=false")
	}

	// Toggling StayAwake must reuse the running session and update hub.cfg.StayAwake
	// without spawning a second server process.
	cfg.StayAwake = false
	c2, _, _, _, _, _, reused2, err := hub.StartAndRegister(cfg, nil)
	if err != nil {
		t.Fatalf("second StartAndRegister failed: %v", err)
	}
	defer c2.Close()
	if !reused2 {
		t.Fatal("expected second StartAndRegister reused=true when only StayAwake changed")
	}
	if launches != 1 {
		t.Fatalf("expected 1 server launch, got %d", launches)
	}

	hub.mu.Lock()
	gotStayAwake := hub.cfg.StayAwake
	snap := hub.cleanupLocked("stopped")
	hub.mu.Unlock()
	hub.performCleanup(snap)

	if gotStayAwake {
		t.Fatal("expected hub.cfg.StayAwake to be updated to false on reuse")
	}
}
