package scrcpy

import (
	"encoding/base64"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"bfr-webui-go/internal/config"
)

// injectText types text into the focused field on the device.
//
// Android's shell `input text` command only supports ASCII: any character
// outside the virtual keyboard map (Vietnamese diacritics, CJK, emoji, ...)
// is silently dropped. With a PC IME (e.g. Vietnamese Telex) that looks like
// text being deleted, because the IME sends Backspace + the composed
// character and only the Backspace lands.
//
// ASCII keeps the fast `input text` path; anything else goes through the
// text_inject.dex helper (tools/text-inject), which injects via
// KeyCharacterMap events or clipboard paste.
func injectText(text string) {
	if text == "" {
		return
	}
	if isPrintableASCII(text) {
		for _, cmd := range inputTextCommands(text) {
			_ = exec.Command(config.SUBin, "-c", cmd).Run()
		}
		return
	}
	if err := injectUnicodeText(text); err != nil {
		log.Printf("[Scrcpy] unicode text injection failed: %v", err)
	}
}

func isPrintableASCII(text string) bool {
	for _, r := range text {
		if r < 0x20 || r > 0x7e {
			return false
		}
	}
	return true
}

// inputTextCommands builds shell-safe `input text` commands for ASCII text.
// Spaces become %s (the input command's own escaping); a literal "%s" in the
// text would also be turned into a space, so the text is split into separate
// commands wherever "%" is immediately followed by "s".
func inputTextCommands(text string) []string {
	var cmds []string
	var seg strings.Builder
	flush := func() {
		if seg.Len() == 0 {
			return
		}
		escaped := strings.ReplaceAll(seg.String(), " ", "%s")
		escaped = strings.ReplaceAll(escaped, "'", `'\''`)
		cmds = append(cmds, fmt.Sprintf("input text '%s'", escaped))
		seg.Reset()
	}
	runes := []rune(text)
	for i, r := range runes {
		seg.WriteRune(r)
		if r == '%' && i+1 < len(runes) && runes[i+1] == 's' {
			flush()
		}
	}
	flush()
	return cmds
}

func findTextInjectDex() string {
	candidates := []string{
		filepath.Join(config.ModuleDir, "bin", "text_inject.dex"),
		"/data/adb/modules/bfr_webui_go/bin/text_inject.dex",
		"./bin/text_inject.dex",
		"bin/text_inject.dex",
	}
	for _, p := range candidates {
		if fi, err := os.Stat(p); err == nil && !fi.IsDir() {
			return p
		}
	}
	return ""
}

// textInjectCommands builds the setup, copy, and run commands for the
// text_inject.dex helper, mirroring execBandManager's staging pattern.
//
// The helper must run as UID 2000 (shell), not as root: it claims the
// com.android.shell package to ClipboardService, and Android rejects that
// claim from UID 0 with "Calling uid 0 does not own package
// com.android.shell", which killed the clipboard-paste fallback that
// unmapped characters (e.g. Vietnamese diacritics) depend on. The shell UID
// owns that package and holds the input-injection permission. The staging
// directory is separate from band_manager's radiotmp so the two helpers
// never fight over ownership.
func textInjectCommands(srcDex, encoded string) (setupCmd, copyCmd, runCmd string) {
	tmpDir := "/data/local/tmp/textinjecttmp"
	targetDex := filepath.Join(tmpDir, "text_inject.dex")
	setupCmd = fmt.Sprintf("mkdir -p %q/dalvik-cache/arm64 && chown -R 2000:2000 %q && chmod -R 777 %q", tmpDir, tmpDir, tmpDir)
	copyCmd = fmt.Sprintf("cp -f %q %q && chown 2000:2000 %q && chmod 444 %q", srcDex, targetDex, targetDex, targetDex)
	runCmd = fmt.Sprintf(
		"su 2000 -c 'ANDROID_DATA=%s CLASSPATH=%s app_process / org.bfr.textinject.TextInject %s'",
		tmpDir, targetDex, encoded,
	)
	return setupCmd, copyCmd, runCmd
}

func injectUnicodeText(text string) error {
	dex := findTextInjectDex()
	if dex == "" {
		return fmt.Errorf("text_inject.dex not found")
	}
	// Base64 keeps the payload shell-safe regardless of its content.
	encoded := base64.StdEncoding.EncodeToString([]byte(text))
	setupCmd, copyCmd, runCmd := textInjectCommands(dex, encoded)
	if out, err := config.ExecSuTimeout(2*time.Second, setupCmd); err != nil {
		return fmt.Errorf("prepare text_inject staging dir: %w: %s", err, strings.TrimSpace(string(out)))
	}
	if out, err := config.ExecSuTimeout(2*time.Second, copyCmd); err != nil {
		return fmt.Errorf("stage text_inject.dex: %w: %s", err, strings.TrimSpace(string(out)))
	}
	out, err := config.ExecSuTimeout(5*time.Second, runCmd)
	if err != nil {
		return fmt.Errorf("%w: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}
