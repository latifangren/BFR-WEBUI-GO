package proxy

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

type NetworkState struct {
	Connected bool   `json:"connected"`
	Transport string `json:"transport"`
	Interface string `json:"interface,omitempty"`
	SSID      string `json:"ssid,omitempty"`
}

type NetworkControlState struct {
	Enabled   bool         `json:"enabled"`
	Network   NetworkState `json:"network"`
	ShouldRun bool         `json:"should_run"`
	Applied   bool         `json:"applied"`
	Reason    string       `json:"reason"`
}

var backgroundManagersOnce sync.Once

func init() { StartProxyBackgroundManagers() }

func StartProxyBackgroundManagers() {
	backgroundManagersOnce.Do(func() { go proxyBackgroundLoop() })
}

func proxyBackgroundLoop() {
	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()
	lastMinute := ""
	for now := range ticker.C {
		settings, _ := LoadBoxSettings()
		if settings.RunCrontab && (settings.UpdateGeo || settings.UpdateSubscription) {
			expr := settings.UpdateInterval
			if expr == "" {
				expr = "0 0,6,12,18 * * *"
			}
			key := now.Format("2006-01-02 15:04")
			if key != lastMinute && CronMatches(expr, now) {
				lastMinute = key
				go func() {
					for _, err := range UpdateConfiguredGeoAndSubscription() {
						BroadcastLog("[BFR-Go] scheduled update failed: " + err.Error())
					}
				}()
			}
		}
		if settings.EnableNetworkServiceControl {
			state := GetNetworkControlState(settings)
			if state.ShouldRun != LoadRuntimeState().Running {
				if state.ShouldRun {
					_ = ControlService("start")
				} else {
					_ = ControlService("stop")
				}
			}
		}
	}
}

func DetectNetworkState() NetworkState {
	state := NetworkState{Transport: "disconnected"}
	out, err := runPrivilegedCmd("ip", "route", "show", "default")
	if err == nil {
		for _, line := range strings.Split(string(out), "\n") {
			fields := strings.Fields(line)
			for i := 0; i+1 < len(fields); i++ {
				if fields[i] == "dev" {
					state.Interface = fields[i+1]
					state.Connected = true
					state.Transport = ClassifyInterface(state.Interface)
					break
				}
			}
			if state.Connected {
				break
			}
		}
	}
	if state.Transport == "wifi" {
		if out, err := runPrivilegedCmd("dumpsys", "wifi"); err == nil {
			state.SSID = ParseWiFiSSID(string(out))
		}
	}
	return state
}

func ClassifyInterface(name string) string {
	name = strings.ToLower(name)
	switch {
	case strings.HasPrefix(name, "wlan"), strings.HasPrefix(name, "wifi"), strings.HasPrefix(name, "swlan"):
		return "wifi"
	case strings.HasPrefix(name, "rmnet"), strings.HasPrefix(name, "ccmni"), strings.HasPrefix(name, "pdp"), strings.HasPrefix(name, "wwan"):
		return "cellular"
	case strings.HasPrefix(name, "eth"), strings.HasPrefix(name, "usb"), strings.HasPrefix(name, "rndis"), strings.HasPrefix(name, "ncm"):
		return "ethernet"
	default:
		return "other"
	}
}

var ssidPattern = regexp.MustCompile(`(?im)(?:SSID|mWifiInfo\.SSID)\s*[:=]\s*["']?([^"'\r\n,}]+)`)

func ParseWiFiSSID(dumpsys string) string {
	m := ssidPattern.FindStringSubmatch(dumpsys)
	if len(m) != 2 {
		return ""
	}
	ssid := strings.TrimSpace(m[1])
	if ssid == "<unknown ssid>" || ssid == "unknown" {
		return ""
	}
	return ssid
}

func EvaluateNetworkPolicy(settings BoxSettings, network NetworkState) (bool, string) {
	if !settings.EnableNetworkServiceControl {
		return LoadRuntimeState().Running, "network service control disabled"
	}
	if !network.Connected || network.Transport == "disconnected" || network.Transport == "cellular" || network.Transport == "ethernet" || network.Transport == "other" {
		if settings.UseModuleOnWiFiDisconnect {
			return true, "proxy enabled while Wi-Fi is disconnected"
		}
		return false, "proxy disabled while Wi-Fi is disconnected"
	}
	if network.Transport != "wifi" {
		return settings.UseModuleOnWiFiDisconnect, "non-Wi-Fi network policy"
	}
	shouldRun := settings.UseModuleOnWiFi
	if settings.UseSSIDMatching && len(settings.WiFiSSIDs) > 0 {
		matched := false
		for _, ssid := range settings.WiFiSSIDs {
			if ssid == network.SSID {
				matched = true
				break
			}
		}
		mode := strings.ToLower(strings.TrimSpace(settings.WiFiListMode))
		if mode == "whitelist" || mode == "white" {
			shouldRun = shouldRun && matched
		} else if mode == "blacklist" || mode == "black" {
			shouldRun = shouldRun && !matched
		}
	}
	if shouldRun {
		return true, "proxy enabled for current Wi-Fi/SSID policy"
	}
	return false, "proxy disabled for current Wi-Fi/SSID policy"
}

func GetNetworkControlState(settings BoxSettings) NetworkControlState {
	network := DetectNetworkState()
	run, reason := EvaluateNetworkPolicy(settings, network)
	runtime := LoadRuntimeState()
	return NetworkControlState{Enabled: settings.EnableNetworkServiceControl, Network: network, ShouldRun: run, Applied: runtime.Running == run, Reason: reason}
}

// CronMatches supports standard five-field cron syntax: wildcards, lists, ranges, and steps.
func CronMatches(expression string, t time.Time) bool {
	f := strings.Fields(expression)
	if len(f) != 5 {
		return false
	}
	values := []int{t.Minute(), t.Hour(), t.Day(), int(t.Month()), int(t.Weekday())}
	mins := []int{0, 0, 1, 1, 0}
	maxs := []int{59, 23, 31, 12, 6}
	for i, x := range f {
		if !cronFieldMatches(x, values[i], mins[i], maxs[i]) {
			return false
		}
	}
	return true
}
func cronFieldMatches(field string, value, min, max int) bool {
	for _, part := range strings.Split(field, ",") {
		step := 1
		base := part
		if p := strings.SplitN(part, "/", 2); len(p) == 2 {
			base = p[0]
			n, e := strconv.Atoi(p[1])
			if e != nil || n <= 0 {
				continue
			}
			step = n
		}
		start, end := min, max
		switch {
		case base == "*" || base == "":
		case strings.Contains(base, "-"):
			p := strings.SplitN(base, "-", 2)
			a, e1 := strconv.Atoi(p[0])
			b, e2 := strconv.Atoi(p[1])
			if e1 != nil || e2 != nil || a < min || b > max || a > b {
				continue
			}
			start, end = a, b
		default:
			n, e := strconv.Atoi(base)
			if e != nil || n < min || n > max {
				continue
			}
			start, end = n, n
		}
		if value >= start && value <= end && (value-start)%step == 0 {
			return true
		}
	}
	return false
}

func loggerWarn(format string, args ...interface{}) {
	BroadcastLog("[BFR-Go] " + fmt.Sprintf(format, args...))
}
