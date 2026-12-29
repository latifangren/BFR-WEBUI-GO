package scrcpy

import (
	"fmt"
	"os/exec"
	"strings"
	"time"

	"bfr-webui-go/internal/config"
)

// SanitizeInput cleans shell special characters like backtick, dollar sign,
// semicolon, backslash, quotes, and other shell operators from text input.
// Retained for compatibility and unit tests; active ASCII input injection uses
// inputTextCommands in text_inject.go.
func SanitizeInput(text string) string {
	if text == "" {
		return ""
	}
	s := strings.ReplaceAll(text, " ", "%s")
	replacer := strings.NewReplacer(
		"`", "",
		"$", "",
		";", "",
		"\\", "",
		"'", "",
		"\"", "",
		"&", "",
		"|", "",
		"<", "",
		">", "",
		"(", "",
		")", "",
		"{", "",
		"}", "",
		"\n", "",
		"\r", "",
	)
	return replacer.Replace(s)
}

type fallbackTouchState struct {
	downX    int
	downY    int
	downTime time.Time
}

func handleInputEvent(evt InputEvent, touch *fallbackTouchState) {
	switch evt.Action {
	case "down":
		touch.downX = evt.X
		touch.downY = evt.Y
		touch.downTime = time.Now()
	case "up":
		dx := evt.X - touch.downX
		if dx < 0 {
			dx = -dx
		}
		dy := evt.Y - touch.downY
		if dy < 0 {
			dy = -dy
		}
		dur := int(time.Since(touch.downTime).Milliseconds())
		if dur <= 0 {
			dur = 50
		}

		if dx < 20 && dy < 20 {
			if evt.X >= 0 && evt.Y >= 0 {
				_ = exec.Command(config.SUBin, "-c", fmt.Sprintf("input tap %d %d", evt.X, evt.Y)).Run()
			}
		} else {
			dur = max(dur, 100)
			_ = exec.Command(config.SUBin, "-c", fmt.Sprintf("input swipe %d %d %d %d %d", touch.downX, touch.downY, evt.X, evt.Y, dur)).Run()
		}
	case "click", "tap":
		if evt.X >= 0 && evt.Y >= 0 {
			_ = exec.Command(config.SUBin, "-c", fmt.Sprintf("input tap %d %d", evt.X, evt.Y)).Run()
		}
	case "swipe":
		dur := evt.Duration
		if dur <= 0 {
			dur = 300
		}
		_ = exec.Command(config.SUBin, "-c", fmt.Sprintf("input swipe %d %d %d %d %d", evt.X, evt.Y, evt.X2, evt.Y2, dur)).Run()
	case "key", "keycode":
		if evt.KeyCode > 0 {
			_ = exec.Command(config.SUBin, "-c", fmt.Sprintf("input keyevent %d", evt.KeyCode)).Run()
		}
	case "text":
		injectText(evt.Text)
	case "back":
		_ = exec.Command(config.SUBin, "-c", "input keyevent 4").Run()
	case "home":
		_ = exec.Command(config.SUBin, "-c", "input keyevent 3").Run()
	case "recents", "app_switch":
		_ = exec.Command(config.SUBin, "-c", "input keyevent 187").Run()
	case "vol_up":
		_ = exec.Command(config.SUBin, "-c", "input keyevent 24").Run()
	case "vol_down":
		_ = exec.Command(config.SUBin, "-c", "input keyevent 25").Run()
	}
}

func normalizePointerID(id int) int {
	if id < 0 {
		return 0
	}
	return id
}

// handleHubInput dispatches an input event to the active Hub.
// Blocking operations (tap/swipe trajectory sleeps, text injection) run asynchronously
// so the WebSocket read loop never stalls.
func handleHubInput(hub *Hub, evt InputEvent) {
	pointerID := normalizePointerID(evt.PointerID)

	switch evt.Action {
	case "down":
		_ = hub.SendTouch(ActionDown, evt.X, evt.Y, pointerID)
	case "move":
		_ = hub.SendTouch(ActionMove, evt.X, evt.Y, pointerID)
	case "up":
		_ = hub.SendTouch(ActionUp, evt.X, evt.Y, pointerID)
	case "cancel":
		_ = hub.SendTouch(ActionCancel, evt.X, evt.Y, pointerID)
	case "request_keyframe":
		go func() { _ = hub.RequestKeyFrame() }()
	case "tap", "click":
		go hub.InjectTouch("tap", evt.X, evt.Y, 0, 0, 0)
	case "swipe":
		go hub.InjectTouch("swipe", evt.X, evt.Y, evt.X2, evt.Y2, evt.Duration)
	case "key", "keycode":
		hub.InjectKey("", evt.KeyCode)
	case "back", "home", "recents", "app_switch", "power", "vol_up", "vol_down", "enter", "tab", "delete", "backspace", "wake", "sleep":
		hub.InjectKey(evt.Action, 0)
	case "screen_power":
		_ = hub.SetScreenPower(evt.On)
	case "screen_power_off":
		_ = hub.SetScreenPower(false)
	case "screen_power_on":
		_ = hub.SetScreenPower(true)
	case "text":
		text := evt.Text
		go injectText(text)
	}
}
