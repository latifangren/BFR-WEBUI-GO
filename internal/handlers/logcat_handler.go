package handlers

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os/exec"
	"strings"
	"sync"

	"bfr-webui-go/internal/auth"
	"bfr-webui-go/internal/config"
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

	cmd, stdout, err := startLogcatCmd(ctx)
	if err != nil {
		if strings.HasPrefix(err.Error(), "pipe:") {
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

	if err := streamCmd(cancel, cmd, stdout, writeWS); err != nil {
		logger.Get().Warnf("logcat", "Logcat output scan failed: %v", err)
	}
}

const (
	logcatScannerInitBuf = 64 * 1024
	logcatScannerMaxBuf  = 256 * 1024
)

func startLogcatCmd(ctx context.Context) (*exec.Cmd, io.ReadCloser, error) {
	cmd := exec.CommandContext(ctx, config.SUBin, "-c", "logcat -v time")
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, nil, fmt.Errorf("pipe: %w", err)
	}
	if err := cmd.Start(); err != nil {
		_ = stdout.Close()
		cmdFallback := exec.CommandContext(ctx, "logcat", "-v", "time")
		stdoutFallback, errPipe := cmdFallback.StdoutPipe()
		if errPipe != nil {
			return nil, nil, fmt.Errorf("start: %w", errPipe)
		}
		if errStart := cmdFallback.Start(); errStart != nil {
			_ = stdoutFallback.Close()
			return nil, nil, fmt.Errorf("start: %w", errStart)
		}
		return cmdFallback, stdoutFallback, nil
	}
	return cmd, stdout, nil
}

// streamCmd reads lines from stdout of an already-started cmd until EOF or writeFn error,
// then cancels ctx, kills the process if still running, and calls cmd.Wait() once.
func streamCmd(cancel context.CancelFunc, cmd *exec.Cmd, stdout io.ReadCloser, writeFn func(string) error) error {
	defer func() {
		if cancel != nil {
			cancel()
		}
		if cmd.Process != nil {
			_ = cmd.Process.Kill()
		}
		_ = cmd.Wait()
	}()

	scanner := bufio.NewScanner(stdout)
	scanner.Buffer(make([]byte, logcatScannerInitBuf), logcatScannerMaxBuf)
	for scanner.Scan() {
		if err := writeFn(scanner.Text() + "\n"); err != nil {
			break
		}
	}
	return scanner.Err()
}
