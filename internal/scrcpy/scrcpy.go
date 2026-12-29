package scrcpy

import (
	"encoding/json"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/websocket"
)

const wsReadWait = 60 * time.Second

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		origin := r.Header.Get("Origin")
		if origin == "" {
			return true
		}
		u, err := url.Parse(origin)
		return err == nil && u.Host != "" && strings.EqualFold(u.Host, r.Host)
	},
}

func parseQueryConfig(r *http.Request) ScrcpyConfig {
	cfg := DefaultConfig()
	q := r.URL.Query()
	if v := q.Get("max_size"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 0 {
			cfg.MaxSize = n
		}
	}
	if v := q.Get("bit_rate"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			cfg.BitRate = n
		}
	}
	if v := q.Get("max_fps"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			cfg.MaxFps = n
		}
	}
	if v := q.Get("display_id"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 0 {
			cfg.DisplayID = n
		}
	}
	if v := q.Get("stay_awake"); v == "false" || v == "0" {
		cfg.StayAwake = false
	}
	if v := q.Get("screen_off"); v == "true" || v == "1" {
		cfg.TurnScreenOff = true
	} else if v := q.Get("turn_screen_off"); v == "true" || v == "1" {
		cfg.TurnScreenOff = true
	}
	return cfg
}

// HandleWebsocket upgrades an HTTP request to a Scrcpy streaming WebSocket session.
func HandleWebsocket(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("[Scrcpy] WebSocket upgrade error: %v", err)
		return
	}
	defer conn.Close()

	cfg := parseQueryConfig(r)
	hub := GetHub()

	client, width, height, videoWidth, videoHeight, lastConfig, reused, hubErr := hub.StartAndRegister(cfg, conn)
	if hubErr != nil {
		runFallbackStream(conn, hubErr)
		return
	}
	defer hub.UnregisterClient(client)

	meta, _ := json.Marshal(map[string]any{
		"type":        "metadata",
		"width":       width,
		"height":      height,
		"videoWidth":  videoWidth,
		"videoHeight": videoHeight,
		"fps":         cfg.MaxFps,
		"engine":      "webcodecs",
		"codec":       "avc1.640033",
		"max_size":    cfg.MaxSize,
		"bit_rate":    cfg.BitRate,
		"displayId":   cfg.DisplayID,
		"encoder":     GetEncoderInfo(),
	})
	client.Send(websocket.TextMessage, meta)

	if len(lastConfig) > 0 {
		client.Send(websocket.BinaryMessage, lastConfig)
	}
	if reused {
		// Ask the running encoder for a fresh IDR so static screens render immediately.
		go func() { _ = hub.RequestKeyFrame() }()
	}

	_ = conn.SetReadDeadline(time.Now().Add(wsReadWait))
	conn.SetPongHandler(func(string) error {
		_ = conn.SetReadDeadline(time.Now().Add(wsReadWait))
		return nil
	})

	defer func() {
		if r := recover(); r != nil {
			log.Printf("[Scrcpy] Recovered panic in WS input loop: %v", r)
		}
	}()

	for {
		_, msgBytes, err := conn.ReadMessage()
		if err != nil {
			break
		}
		_ = conn.SetReadDeadline(time.Now().Add(wsReadWait))

		var evt InputEvent
		if err := json.Unmarshal(msgBytes, &evt); err != nil {
			continue
		}
		handleHubInput(hub, evt)
	}
}
