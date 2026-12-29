package scrcpy

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"bfr-webui-go/internal/config"
)

type serverProcess struct {
	cmd  *exec.Cmd
	done chan struct{}
}

// FindJar looks for scrcpy-server.jar in known module/local locations.
func FindJar() (string, error) {
	candidates := []string{
		"/data/adb/modules_update/bfr_webui_go/bin/scrcpy-server.jar",
		filepath.Join(config.ModuleDir, "bin", "scrcpy-server.jar"),
		"/data/adb/modules/bfr_webui_go/bin/scrcpy-server.jar",
		"bin/scrcpy-server.jar",
		filepath.Join(".", "bin", "scrcpy-server.jar"),
	}

	for _, p := range candidates {
		if fi, err := os.Stat(p); err == nil && !fi.IsDir() {
			return p, nil
		}
	}
	return "", fmt.Errorf("scrcpy-server.jar not found in known locations")
}

// buildServerCmd builds the shell command string that launches org.server.scrcpy.Server.
func buildServerCmd(jarPath string, cfg ScrcpyConfig) string {
	maxSize := cfg.MaxSize
	if maxSize < 0 {
		maxSize = 1280
	}
	bitRate := cfg.BitRate
	if bitRate <= 0 {
		bitRate = 8000000
	}

	// The server parses --display-id= to choose which display to mirror;
	// DisplayID 2 is the Virtual sentinel: an own-content virtual display
	// (1920x1080/160dpi) that works while a foldable is folded, when the
	// physical main display is off and renders nothing.
	displayArg := fmt.Sprintf("--display-id=%d", cfg.DisplayID)
	if cfg.DisplayID == 2 {
		displayArg = "--new-display=1920x1080/160"
	}
	return fmt.Sprintf(
		"cd / && CLASSPATH=%s app_process / org.server.scrcpy.Server 127.0.0.1 %d %d true false h264 - %d %s",
		jarPath, maxSize, bitRate, cfg.MaxFps, displayArg,
	)
}

// killLeftoverServer stops any lingering org.server.scrcpy.Server app_process.
//
// Global pkill is intentionally kept for this singleton design instead of
// restricting termination to the Go child PID or process group:
//  1. Hub is a singleton owning TCP 127.0.0.1:7007, so at most one
//     org.server.scrcpy.Server instance may exist on the device at a time.
//  2. On Android/Magisk, `su -c` executes the target shell and app_process
//     under magiskd rather than inside the Go child's process group, so
//     killing only cmd.Process (or its pgid) leaves app_process holding 7007.
//  3. After a webui crash, SIGKILL, or redeploy, no PID is recorded for the
//     orphaned server, so global cleanup is required to free port 7007 before
//     the next start.
//
// Note: run this via direct root `sh -c` (not `su -c`) so Magisk's notify
// command argv does not echo the unescaped class name; the bracket trick
// prevents the `sh -c` wrapper itself from matching `pkill -f`.
func killLeftoverServer() {
	_ = exec.Command("sh", "-c", "pkill -9 -f '[o]rg.server.scrcpy.Server' 2>/dev/null || true").Run()
}

func startServerProcess(jarPath string, cfg ScrcpyConfig) (*serverProcess, error) {
	killLeftoverServer()
	time.Sleep(150 * time.Millisecond)

	cmdStr := buildServerCmd(jarPath, cfg)

	cmd := exec.Command(config.SUBin, "-c", cmdStr)
	cmd.Dir = "/"
	if err := cmd.Start(); err != nil {
		// Fallback to plain sh
		cmd = exec.Command("sh", "-c", cmdStr)
		cmd.Dir = "/"
		if err := cmd.Start(); err != nil {
			return nil, err
		}
	}

	done := make(chan struct{})
	go func() {
		_ = cmd.Wait()
		close(done)
	}()

	return &serverProcess{cmd: cmd, done: done}, nil
}

func stopServerProcess(proc *serverProcess) {
	if proc != nil && proc.cmd != nil && proc.cmd.Process != nil {
		_ = proc.cmd.Process.Kill()
	}
	// Also terminate the child app_process spawned under su -c.
	killLeftoverServer()
}

var (
	cachedEncoderInfo string
	encoderOnce       sync.Once
)

// GetEncoderInfo discovers and caches the Android device's hardware H.264 encoder details.
func GetEncoderInfo() string {
	encoderOnce.Do(func() {
		// Inspect Android media codec configuration XMLs
		paths := []string{
			"/vendor/etc/media_codecs_c2.xml",
			"/vendor/etc/media_codecs_performance_c2.xml",
			"/vendor/etc/media_codecs.xml",
			"/system/etc/media_codecs.xml",
		}
		for _, p := range paths {
			content, err := os.ReadFile(p)
			if err == nil {
				s := string(content)
				if strings.Contains(s, "c2.qti.avc.encoder") {
					cachedEncoderInfo = "Qualcomm c2.qti.avc (Hardware GPU/VPU)"
					return
				}
				if strings.Contains(s, "OMX.qcom.video.encoder.avc") {
					cachedEncoderInfo = "Qualcomm OMX.qcom.video.encoder.avc (Hardware)"
					return
				}
				if strings.Contains(s, "c2.exynos.h264.encoder") || strings.Contains(s, "OMX.Exynos.AVC.Encoder") {
					cachedEncoderInfo = "Samsung Exynos AVC (Hardware GPU/VPU)"
					return
				}
				if strings.Contains(s, "c2.mtk.avc.encoder") || strings.Contains(s, "OMX.MTK.VIDEO.ENCODER.AVC") {
					cachedEncoderInfo = "MediaTek AVC (Hardware VPU)"
					return
				}
			}
		}

		// Fallback to ro.board.platform / ro.hardware
		out, err := exec.Command("getprop", "ro.board.platform").Output()
		if err == nil {
			plat := strings.TrimSpace(string(out))
			if plat != "" {
				cachedEncoderInfo = fmt.Sprintf("Hardware MediaCodec (SoC: %s)", plat)
				return
			}
		}

		cachedEncoderInfo = "Android MediaCodec video/avc (Hardware)"
	})
	return cachedEncoderInfo
}
