package handlers

import (
	"context"
	"errors"
	"log"
	"net/http"
	"net/url"
	"strings"
	"sync"

	"bfr-webui-go/internal/auth"
	"bfr-webui-go/internal/logcat"
	"bfr-webui-go/internal/logger"
	"github.com/gorilla/websocket"
)

var upgraderLogcat = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		origin := r.Header.Get("Origin")
		if origin == "" {
			return true
		}
		u, err := url.Parse(origin)
		return err == nil && u.Host != "" && strings.EqualFold(u.Host, r.Host)
	},
}

type LogcatHandler struct {
	authMgr *auth.Manager
}

func NewLogcatHandler(authMgr *auth.Manager) *LogcatHandler {
	return &LogcatHandler{authMgr: authMgr}
}

func (h *LogcatHandler) HandleWS(w http.ResponseWriter, r *http.Request) {
	token := h.authMgr.GetTokenFromRequest(r)
	if !h.authMgr.ValidateSession(token) {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	conn, err := upgraderLogcat.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("Logcat WS upgrade error: %v", err)
		return
	}
	defer conn.Close()

	conn.SetReadLimit(512 * 1024)
	logger.Get().Infof("logcat", "Live logcat stream connected from %s", r.RemoteAddr)
	defer logger.Get().Infof("logcat", "Live logcat stream closed from %s", r.RemoteAddr)

	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()

	cmd, stdout, err := logcat.Start(ctx)
	if err != nil {
		if errors.Is(err, logcat.ErrPipe) {
			_ = conn.WriteMessage(websocket.TextMessage, []byte("Failed to pipe logcat stdout\r\n"))
		} else {
			_ = conn.WriteMessage(websocket.TextMessage, []byte("Failed to start logcat process\r\n"))
		}
		return
	}

	var writeMux sync.Mutex
	writeWS := func(msg string) error {
		writeMux.Lock()
		defer writeMux.Unlock()
		return conn.WriteMessage(websocket.TextMessage, []byte(msg))
	}

	// Incoming message discarder loop (handles close signal)
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			if _, _, err := conn.ReadMessage(); err != nil {
				cancel()
				break
			}
		}
	}()
	defer func() {
		_ = conn.Close()
		<-done
	}()

	if err := logcat.StreamCmd(cancel, cmd, stdout, writeWS); err != nil {
		logger.Get().Warnf("logcat", "Logcat output scan failed: %v", err)
	}
}
