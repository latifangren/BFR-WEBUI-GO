package scrcpy

import (
	"context"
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

func injectUnicodeText(text string) error {
	dex := findTextInjectDex()
	if dex == "" {
		return fmt.Errorf("text_inject.dex not found")
	}
	// Base64 keeps the payload shell-safe regardless of its content.
	encoded := base64.StdEncoding.EncodeToString([]byte(text))
	cmd := fmt.Sprintf("CLASSPATH=%s app_process / org.bfr.textinject.TextInject %s", dex, encoded)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, config.SUBin, "-c", cmd).CombinedOutput()
	if err != nil {
		return fmt.Errorf("%w: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}
