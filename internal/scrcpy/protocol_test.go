package scrcpy

import (
	"bytes"
	"encoding/binary"
	"net"
	"net/http/httptest"
	"testing"
)

func TestFramePacket(t *testing.T) {
	got := framePacket(PacketTypeControl, []byte{0xAA, 0xBB})
	want := []byte{0x00, 0x00, 0x00, 0x03, PacketTypeControl, 0xAA, 0xBB}
	if !bytes.Equal(got, want) {
		t.Fatalf("framePacket = %v, want %v", got, want)
	}
}

func TestWriteCommandPacket_VideoNewKeyFrame(t *testing.T) {
	serverConn, clientConn := net.Pipe()
	defer serverConn.Close()
	defer clientConn.Close()

	errCh := make(chan error, 1)
	go func() {
		errCh <- writeCommandPacket(clientConn, CmdVideoNewKeyFrame, nil)
	}()

	buf := make([]byte, 6)
	if _, err := serverConn.Read(buf); err != nil {
		t.Fatalf("read failed: %v", err)
	}
	if err := <-errCh; err != nil {
		t.Fatalf("writeCommandPacket failed: %v", err)
	}

	want := []byte{0, 0, 0, 2, 3, 1}
	if !bytes.Equal(buf, want) {
		t.Fatalf("VIDEO_NEW_KEY_FRAME bytes = %v, want %v", buf, want)
	}
}

func TestScreenPowerPacket(t *testing.T) {
	off := screenPowerPacket(false)
	if len(off) != 8 {
		t.Fatalf("len = %d, want 8", len(off))
	}
	if cmd := binary.BigEndian.Uint32(off[0:4]); cmd != 99 {
		t.Fatalf("cmd = %d, want 99", cmd)
	}
	if mode := binary.BigEndian.Uint32(off[4:8]); mode != PowerModeOff {
		t.Fatalf("off mode = %d, want %d", mode, PowerModeOff)
	}

	on := screenPowerPacket(true)
	if mode := binary.BigEndian.Uint32(on[4:8]); mode != PowerModeNormal {
		t.Fatalf("on mode = %d, want %d", mode, PowerModeNormal)
	}
}

func TestTouchPacket_PreservesPointerID(t *testing.T) {
	pkt := touchPacket(ActionMove, 420, 980, 7)
	if len(pkt) != 20 {
		t.Fatalf("len = %d, want 20", len(pkt))
	}
	if got := int(binary.BigEndian.Uint32(pkt[0:4])); got != ActionMove {
		t.Fatalf("action = %d, want %d", got, ActionMove)
	}
	if got := int(binary.BigEndian.Uint32(pkt[4:8])); got != 0 {
		t.Fatalf("button = %d, want 0", got)
	}
	if got := int(binary.BigEndian.Uint32(pkt[8:12])); got != 420 {
		t.Fatalf("x = %d, want 420", got)
	}
	if got := int(binary.BigEndian.Uint32(pkt[12:16])); got != 980 {
		t.Fatalf("y = %d, want 980", got)
	}
	if got := int(binary.BigEndian.Uint32(pkt[16:20])); got != 7 {
		t.Fatalf("pointerId = %d, want 7", got)
	}
}

func TestVideoWSMessage(t *testing.T) {
	nal := []byte{0x00, 0x00, 0x00, 0x01, 0x67}
	msg := videoWSMessage(VideoFlagConfig, 123456789, nal)
	if len(msg) != 9+len(nal) {
		t.Fatalf("len = %d, want %d", len(msg), 9+len(nal))
	}
	if msg[0] != VideoFlagConfig {
		t.Fatalf("flag = %d, want %d", msg[0], VideoFlagConfig)
	}
	if pts := binary.BigEndian.Uint64(msg[1:9]); pts != 123456789 {
		t.Fatalf("pts = %d, want 123456789", pts)
	}
	if !bytes.Equal(msg[9:], nal) {
		t.Fatalf("nal = %v, want %v", msg[9:], nal)
	}
}

func TestParseQueryConfig(t *testing.T) {
	req := httptest.NewRequest("GET", "/api/scrcpy/ws?max_size=960&bit_rate=2500000&max_fps=30&display_id=2&turn_screen_off=1", nil)
	cfg := parseQueryConfig(req)
	if cfg.MaxSize != 960 || cfg.BitRate != 2500000 || cfg.MaxFps != 30 || cfg.DisplayID != 2 || !cfg.TurnScreenOff {
		t.Fatalf("unexpected parsed config: %+v", cfg)
	}

	def := parseQueryConfig(httptest.NewRequest("GET", "/api/scrcpy/ws?max_size=-1&bit_rate=0&max_fps=0&stay_awake=false&screen_off=true", nil))
	if def.MaxSize != DefaultConfig().MaxSize || def.BitRate != DefaultConfig().BitRate || def.MaxFps != DefaultConfig().MaxFps || def.StayAwake || !def.TurnScreenOff {
		t.Fatalf("unexpected fallback/screen_off config: %+v", def)
	}
}
