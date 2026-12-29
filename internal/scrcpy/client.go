package scrcpy

import (
	"encoding/json"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gorilla/websocket"
)

type wsMessage struct {
	msgType int
	data    []byte
}

// WSClient represents a connected WebSocket client with non-blocking send and single-goroutine writing.
type WSClient struct {
	hub         *Hub
	conn        *websocket.Conn
	send        chan wsMessage
	done        chan struct{}
	doneOnce    sync.Once
	closeOnce   sync.Once
	pumpRunning atomic.Bool
	finalStatus atomic.Pointer[wsMessage]
}

// NewWSClient creates a new WSClient instance.
func NewWSClient(hub *Hub, conn *websocket.Conn) *WSClient {
	return &WSClient{
		hub:  hub,
		conn: conn,
		send: make(chan wsMessage, 64),
		done: make(chan struct{}),
	}
}

// Send queues a message for transmission; drops the frame non-blockingly if buffer is full.
func (c *WSClient) Send(msgType int, data []byte) bool {
	select {
	case <-c.done:
		return false
	default:
	}

	msg := wsMessage{msgType: msgType, data: data}
	select {
	case c.send <- msg:
		return true
	default:
		// Drop frame to prevent slow client from stalling the entire hub read loop
		return false
	}
}

// SendStatus queues a JSON status notification for the client.
func (c *WSClient) SendStatus(state, reason string) bool {
	payload, err := json.Marshal(map[string]string{
		"type":   "status",
		"state":  state,
		"reason": reason,
	})
	if err != nil {
		return false
	}
	return c.Send(websocket.TextMessage, payload)
}

func (c *WSClient) markDone() {
	c.doneOnce.Do(func() {
		close(c.done)
	})
}

// CloseWithStatus stops further sends immediately, ensures writePump transmits
// the final JSON status message before closing the socket, and closes the client.
func (c *WSClient) CloseWithStatus(state, reason string) {
	payload, err := json.Marshal(map[string]string{
		"type":   "status",
		"state":  state,
		"reason": reason,
	})
	if err == nil {
		msg := &wsMessage{msgType: websocket.TextMessage, data: payload}
		c.finalStatus.CompareAndSwap(nil, msg)
	}
	c.markDone()
	if !c.pumpRunning.Load() {
		c.Close()
	}
}

// Close closes the client's done channel and underlying WebSocket connection safely.
func (c *WSClient) Close() {
	c.markDone()
	c.closeOnce.Do(func() {
		if c.conn != nil {
			_ = c.conn.Close()
		}
	})
}

// writePump is the ONLY goroutine allowed to call write methods on c.conn.
func (c *WSClient) writePump() {
	c.pumpRunning.Store(true)
	ticker := time.NewTicker(20 * time.Second)
	defer func() {
		ticker.Stop()
		if final := c.finalStatus.Swap(nil); final != nil && c.conn != nil {
			_ = c.conn.SetWriteDeadline(time.Now().Add(1 * time.Second))
			_ = c.conn.WriteMessage(final.msgType, final.data)
		}
		c.Close()
		if c.hub != nil {
			c.hub.UnregisterClient(c)
		}
	}()

	for {
		select {
		case <-c.done:
			return

		case msg, ok := <-c.send:
			if !ok {
				return
			}
			if c.conn != nil {
				_ = c.conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
				if err := c.conn.WriteMessage(msg.msgType, msg.data); err != nil {
					return
				}
			}

		case <-ticker.C:
			if c.conn != nil {
				_ = c.conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
				if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
					return
				}
			}
		}
	}
}
