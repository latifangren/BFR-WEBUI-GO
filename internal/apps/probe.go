package apps

import (
	"strings"
	"sync"
	"time"
)

var (
	probeMu  sync.Mutex
	probeCap *Capabilities
	probeAt  time.Time
)

// ProbeCapabilities detects what this device actually supports, so the UI
// enables only the buttons that can work here. Results are cached for
// 5 minutes; ProbeCapabilitiesCached is what handlers call.
func ProbeCapabilities() Capabilities {
	probeMu.Lock()
	defer probeMu.Unlock()
	if probeCap != nil && time.Since(probeAt) < 5*time.Minute {
		return *probeCap
	}
	cap := probeCapabilitiesOnce()
	probeCap = &cap
	probeAt = time.Now()
	return cap
}

func probeCapabilitiesOnce() Capabilities {
	cap := Capabilities{ProbedAt: now()}

	// Root: `id -u` through su must print 0.
	if out, err := runSu(procTimeout, "id", "-u"); err == nil && strings.TrimSpace(string(out)) == "0" {
		cap.RootAvailable = true
	}
	// pm present?
	if out, err := runSu(procTimeout, "command", "-v", "pm"); err == nil && strings.TrimSpace(string(out)) != "" {
		cap.PMAvailable = true
	}
	if !cap.PMAvailable {
		return cap
	}
	// Android version.
	if out, err := runSu(procTimeout, "getprop", "ro.build.version.release"); err == nil {
		cap.AndroidRelease = strings.TrimSpace(string(out))
	}
	if out, err := runSu(procTimeout, "getprop", "ro.build.version.sdk"); err == nil {
		cap.AndroidSDK = strings.TrimSpace(string(out))
	}
	// `pm clear --cache-only` — present on newer Android, absent on some
	// Android 9/10 builds. Detected from the help text, never assumed.
	if out, err := runSu(procTimeout, "pm", "clear", "--help"); err == nil {
		cap.CacheOnlySupported = strings.Contains(string(out), "cache-only")
	}
	// `pm trim-caches` — same treatment.
	if out, err := runSu(procTimeout, "pm"); err == nil {
		cap.TrimCachesSupported = strings.Contains(string(out), "trim-caches")
	}
	return cap
}

// ProbeCapabilitiesCached is the handler-facing probe (cached).
func ProbeCapabilitiesCached() Capabilities {
	return ProbeCapabilities()
}
