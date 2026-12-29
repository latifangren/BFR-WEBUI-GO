package scrcpy

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image/jpeg"
	"image/png"
	"log"
	"os/exec"
	"sync"
	"sync/atomic"
	"time"

	"bfr-webui-go/internal/bufferpool"
	"bfr-webui-go/internal/config"
	"github.com/gorilla/websocket"
)

func captureScreenFrame() ([]byte, error) {
	out, err := exec.Command(config.SUBin, "-c", "screencap -p").Output()
	if err != nil || len(out) == 0 {
		out, err = exec.Command("/system/bin/screencap", "-p").Output()
		if err != nil || len(out) == 0 {
			return nil, fmt.Errorf("screencap failed: %v", err)
		}
	}

	img, err := png.Decode(bytes.NewReader(out))
	if err == nil {
		buf := bufferpool.GetBuffer()
		defer bufferpool.PutBuffer(buf)
		if err := jpeg.Encode(buf, img, &jpeg.Options{Quality: 50}); err == nil {
			encoded := make([]byte, buf.Len())
			copy(encoded, buf.Bytes())
			return encoded, nil
		}
	}

	return out, nil
}

// runFallbackStream falls back to legacy screencap polling when scrcpy-server is unavailable.
// An in-flight guard ensures slow captures never pile up concurrent screencap processes.
func runFallbackStream(conn *websocket.Conn, hubErr error) {
	log.Printf("[Scrcpy] Hub start failed (%v), falling back to legacy screencap stream", hubErr)
	fallbackMeta, _ := json.Marshal(map[string]any{
		"type":   "metadata",
		"width":  1080,
		"height": 2400,
		"fps":    3,
		"engine": "mjpeg",
	})
	_ = conn.WriteMessage(websocket.TextMessage, fallbackMeta)

	done := make(chan struct{})
	var writeMux sync.Mutex

	go func() {
		defer close(done)
		defer func() {
			if r := recover(); r != nil {
				log.Printf("[Scrcpy] Recovered panic in fallback input reader: %v", r)
			}
		}()
		touch := &fallbackTouchState{}
		for {
			_, msgBytes, err := conn.ReadMessage()
			if err != nil {
				break
			}
			_ = conn.SetReadDeadline(time.Now().Add(wsReadWait))
			var evt InputEvent
			if err := json.Unmarshal(msgBytes, &evt); err == nil {
				handleInputEvent(evt, touch)
			}
		}
	}()

	defer func() {
		if r := recover(); r != nil {
			log.Printf("[Scrcpy] Recovered panic in fallback screencap loop: %v", r)
		}
	}()

	ticker := time.NewTicker(300 * time.Millisecond)
	defer ticker.Stop()

	var capturing atomic.Bool
	writeErr := make(chan error, 1)

	for {
		select {
		case <-done:
			return
		case err := <-writeErr:
			if err != nil {
				return
			}
		case <-ticker.C:
			if !capturing.CompareAndSwap(false, true) {
				continue
			}
			go func() {
				defer capturing.Store(false)
				frameData, err := captureScreenFrame()
				if err != nil || len(frameData) == 0 {
					return
				}
				select {
				case <-done:
					return
				default:
				}
				writeMux.Lock()
				_ = conn.SetWriteDeadline(time.Now().Add(1 * time.Second))
				err = conn.WriteMessage(websocket.BinaryMessage, frameData)
				writeMux.Unlock()
				if err != nil {
					select {
					case writeErr <- err:
					default:
					}
				}
			}()
		}
	}
}
