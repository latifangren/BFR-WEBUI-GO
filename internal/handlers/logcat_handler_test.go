package handlers

import (
	"context"
	"errors"
	"os/exec"
	"strings"
	"testing"
)

func TestLogcatStreamCmd_StreamsLongLineAndReaps(t *testing.T) {
	longLine := strings.Repeat("A", 100*1024) // > 64KB default scanner limit, < 256KB max
	ctx, cancel := context.WithCancel(context.Background())

	cmd := exec.CommandContext(ctx, "sh", "-c", "printf '%s\\n' "+longLine)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatalf("StdoutPipe failed: %v", err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatalf("Start failed: %v", err)
	}

	var got []string
	err = streamCmd(cancel, cmd, stdout, func(msg string) error {
		got = append(got, msg)
		return nil
	})
	if err != nil {
		t.Fatalf("streamCmd returned unexpected error: %v", err)
	}
	if len(got) != 1 || got[0] != longLine+"\n" {
		t.Fatalf("expected 1 line of length %d, got %d lines (first len=%d)", len(longLine)+1, len(got), len(got[0]))
	}
	if cmd.ProcessState == nil || !cmd.ProcessState.Exited() {
		t.Fatalf("expected process to be reaped via Wait(), got ProcessState=%v", cmd.ProcessState)
	}
}

func TestLogcatStreamCmd_KillsAndReapsOnWriteError(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())

	cmd := exec.CommandContext(ctx, "sh", "-c", "echo first; sleep 30")
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatalf("StdoutPipe failed: %v", err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatalf("Start failed: %v", err)
	}

	writeErr := errors.New("ws closed")
	err = streamCmd(cancel, cmd, stdout, func(msg string) error {
		return writeErr
	})
	if err != nil {
		t.Fatalf("streamCmd returned unexpected scanner error: %v", err)
	}
	if ctx.Err() == nil {
		t.Fatalf("expected context to be canceled on early return")
	}
	if cmd.ProcessState == nil {
		t.Fatalf("expected process to be reaped via Wait() on write error")
	}
}
