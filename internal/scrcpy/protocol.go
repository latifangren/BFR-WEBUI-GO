package scrcpy

import (
	"encoding/binary"
	"net"
	"time"
)

const (
	ScrcpyServerPort = 7007

	// Scrcpy wire packet types (byte 0 of frame payload).
	PacketTypeVideo   byte = 1
	PacketTypeControl byte = 2
	PacketTypeCommand byte = 3

	// Command types carried by PacketTypeCommand (matching CommandPacket.java).
	CmdVideoNewKeyFrame byte = 1

	// Android SurfaceControl display power modes.
	PowerModeOff    = 0
	PowerModeNormal = 2

	// Android MotionEvent actions.
	ActionDown   = 0
	ActionUp     = 1
	ActionMove   = 2
	ActionCancel = 3

	// WebSocket video frame header flag (byte 0 of WS binary message).
	VideoFlagDelta  byte = 0
	VideoFlagKey    byte = 1
	VideoFlagConfig byte = 2

	defaultControlWriteTimeout = 2 * time.Second
	maxScrcpyPacketSize        = 10 * 1024 * 1024
)

// ScrcpyConfig holds streaming and device configuration for scrcpy-server.
type ScrcpyConfig struct {
	MaxSize       int  `json:"max_size"`
	BitRate       int  `json:"bit_rate"`
	MaxFps        int  `json:"max_fps"`
	DisplayID     int  `json:"display_id"`
	StayAwake     bool `json:"stay_awake"`
	TurnScreenOff bool `json:"turn_screen_off"`
}

// DefaultConfig returns optimal default streaming parameters.
func DefaultConfig() ScrcpyConfig {
	return ScrcpyConfig{
		MaxSize:       1280,
		BitRate:       4000000, // 4 Mbps
		MaxFps:        60,
		DisplayID:     0,
		StayAwake:     true,
		TurnScreenOff: false,
	}
}

// InputEvent represents a JSON input or control message received from a WebSocket client.
type InputEvent struct {
	Action    string `json:"action"`
	X         int    `json:"x"`
	Y         int    `json:"y"`
	X2        int    `json:"x2"`
	Y2        int    `json:"y2"`
	Duration  int    `json:"duration"`
	Text      string `json:"text"`
	KeyCode   int    `json:"keycode"`
	PointerID int    `json:"pointerId"`
	On        bool   `json:"on"`
}

// framePacket wraps payload bytes with the scrcpy length prefix and packet type:
// [len(4B BE), type(1B), data...], where len = 1 + len(data).
func framePacket(typeByte byte, data []byte) []byte {
	packetSize := 1 + len(data)
	buf := make([]byte, 4+packetSize)
	binary.BigEndian.PutUint32(buf[0:4], uint32(packetSize))
	buf[4] = typeByte
	copy(buf[5:], data)
	return buf
}

// writePacketWithDeadline writes pkt to conn with a bounded write deadline.
func writePacketWithDeadline(conn net.Conn, pkt []byte, timeout time.Duration) error {
	if timeout > 0 {
		_ = conn.SetWriteDeadline(time.Now().Add(timeout))
	}
	_, err := conn.Write(pkt)
	return err
}

// writeControlPacket writes a ControlPacket (Type 2) with a write deadline.
func writeControlPacket(conn net.Conn, data []byte) error {
	return writePacketWithDeadline(conn, framePacket(PacketTypeControl, data), defaultControlWriteTimeout)
}

// writeCommandPacket writes a CommandPacket (Type 3):
// [len(4B BE), 3, cmdType, data...], where len = 2 + len(data).
// For VIDEO_NEW_KEY_FRAME with empty data, the exact bytes are [0, 0, 0, 2, 3, 1].
func writeCommandPacket(conn net.Conn, cmdType byte, data []byte) error {
	payload := make([]byte, 1+len(data))
	payload[0] = cmdType
	copy(payload[1:], data)
	return writePacketWithDeadline(conn, framePacket(PacketTypeCommand, payload), defaultControlWriteTimeout)
}

// screenPowerPacket encodes custom command 99 to toggle physical display power.
func screenPowerPacket(on bool) []byte {
	mode := PowerModeOff
	if on {
		mode = PowerModeNormal
	}
	data := make([]byte, 8)
	binary.BigEndian.PutUint32(data[0:4], 99)
	binary.BigEndian.PutUint32(data[4:8], uint32(mode))
	return data
}

// keyPacket encodes an Android keycode control payload.
func keyPacket(keycode int) []byte {
	data := make([]byte, 4)
	binary.BigEndian.PutUint32(data, uint32(keycode))
	return data
}

// touchPacket encodes an Android touch control payload.
func touchPacket(action, x, y, pointerId int) []byte {
	data := make([]byte, 20)
	binary.BigEndian.PutUint32(data[0:4], uint32(action))
	binary.BigEndian.PutUint32(data[4:8], 0) // button
	binary.BigEndian.PutUint32(data[8:12], uint32(x))
	binary.BigEndian.PutUint32(data[12:16], uint32(y))
	binary.BigEndian.PutUint32(data[16:20], uint32(pointerId))
	return data
}

// videoWSMessage encodes a binary frame for WebSocket clients:
// [0]: flag (2=Config, 1=Key, 0=Delta)
// [1..8]: PTS (uint64 big-endian)
// [9..]: NAL bytes
func videoWSMessage(flag byte, pts uint64, nalData []byte) []byte {
	msg := make([]byte, 9+len(nalData))
	msg[0] = flag
	binary.BigEndian.PutUint64(msg[1:9], pts)
	copy(msg[9:], nalData)
	return msg
}
