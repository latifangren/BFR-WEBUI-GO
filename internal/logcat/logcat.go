package logcat

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"

	"bfr-webui-go/internal/config"
)

const (
	// ScannerInitBuf is the initial buffer size allocated for scanning logcat lines.
	ScannerInitBuf = 64 * 1024
	// ScannerMaxBuf is the maximum logcat line size allowed before returning bufio.ErrTooLong.
	ScannerMaxBuf = 256 * 1024
)

var (
	// ErrPipe indicates stdout pipe creation failed before starting logcat.
	ErrPipe = errors.New("failed to pipe logcat stdout")
	// ErrStart indicates neither the privileged nor fallback logcat process could start.
	ErrStart = errors.New("failed to start logcat process")
)

// Start launches logcat via config.SUBin, falling back to direct logcat execution on failure.
// The caller must pass the returned cmd and stdout to StreamCmd (or wait/close them).
func Start(ctx context.Context) (*exec.Cmd, io.ReadCloser, error) {
	cmd := exec.CommandContext(ctx, config.SUBin, "-c", "logcat -v time")
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, nil, fmt.Errorf("%w: %v", ErrPipe, err)
	}
	if err := cmd.Start(); err != nil {
		_ = stdout.Close()
		cmdFallback := exec.CommandContext(ctx, "logcat", "-v", "time")
		stdoutFallback, errPipe := cmdFallback.StdoutPipe()
		if errPipe != nil {
			return nil, nil, fmt.Errorf("%w: %v", ErrStart, errPipe)
		}
		if errStart := cmdFallback.Start(); errStart != nil {
			_ = stdoutFallback.Close()
			return nil, nil, fmt.Errorf("%w: %v", ErrStart, errStart)
		}
		return cmdFallback, stdoutFallback, nil
	}
	return cmd, stdout, nil
}

// StreamCmd reads lines from stdout of an already-started cmd until EOF or writeFn error,
// then cancels ctx, kills the process if still running, and calls cmd.Wait() once.
func StreamCmd(cancel context.CancelFunc, cmd *exec.Cmd, stdout io.ReadCloser, writeFn func(string) error) error {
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
	scanner.Buffer(make([]byte, ScannerInitBuf), ScannerMaxBuf)
	for scanner.Scan() {
		if err := writeFn(scanner.Text() + "\n"); err != nil {
			break
		}
	}
	return scanner.Err()
}
