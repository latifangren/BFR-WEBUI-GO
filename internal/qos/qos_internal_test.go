package qos

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInternalHasTCCmd(t *testing.T) {
	hasTC := hasTCCmd()
	t.Logf("hasTCCmd returned: %v", hasTC)
}

func TestInternalApplyTCHTBProfiles(t *testing.T) {
	tempDir := t.TempDir()
	t.Setenv("BFR_DATA_DIR", tempDir)

	mgr := newManager()
	mgr.detectedIface = "wlan0"

	// 1. Gaming preset with tc engine
	gamingCfg := &QoSConfig{
		Enabled:          true,
		Preset:           "gaming",
		Engine:           "tc",
		GlobalDownload:   50,
		GlobalUpload:     20,
		PrioritizeGaming: true,
		PrioritizeVoip:   true,
		ClientLimits: []ClientLimit{
			{IP: "192.168.43.10", DownloadLimit: 10, UploadLimit: 5, Priority: "gaming", Enabled: true},
		},
	}
	_ = mgr.ApplyQoS(gamingCfg)

	// 2. Fair preset with tc engine
	fairCfg := &QoSConfig{
		Enabled:        true,
		Preset:         "fair",
		Engine:         "tc",
		GlobalDownload: 10,
		GlobalUpload:   5,
		ClientLimits: []ClientLimit{
			{IP: "192.168.43.20", DownloadLimit: 2, UploadLimit: 1, Priority: "browsing", Enabled: true},
		},
	}
	_ = mgr.ApplyQoS(fairCfg)

	// 3. Custom / saver preset with tc engine
	saverCfg := &QoSConfig{
		Enabled:        true,
		Preset:         "saver",
		Engine:         "tc",
		GlobalDownload: 5,
		GlobalUpload:   2,
	}
	_ = mgr.ApplyQoS(saverCfg)

	// 4. IPTables mangle engine
	mangleCfg := &QoSConfig{
		Enabled:          true,
		Preset:           "gaming",
		Engine:           "iptables",
		GlobalDownload:   50,
		GlobalUpload:     20,
		PrioritizeGaming: true,
		PrioritizeVoip:   true,
		ClientLimits: []ClientLimit{
			{IP: "192.168.43.10", DownloadLimit: 10, UploadLimit: 5, Priority: "strict", Enabled: true},
		},
	}
	_ = mgr.ApplyQoS(mangleCfg)

	// 5. Disabled config
	_ = mgr.ApplyQoS(&QoSConfig{
		Enabled: false,
	})
}

func TestInternalSaveConfigAndCorrupted(t *testing.T) {
	tempDir := t.TempDir()
	t.Setenv("BFR_DATA_DIR", tempDir)
	dataPath := filepath.Join(tempDir, "qos.json")

	mgr := newManager()
	mgr.dataPath = dataPath

	// Nil config error
	if err := mgr.SaveConfig(nil); err == nil {
		t.Error("expected error saving nil config")
	}

	// Corrupted file -> fallback
	_ = os.WriteFile(dataPath, []byte("invalid json {{"), 0644)
	cfg, err := mgr.LoadConfig()
	if err != nil || cfg == nil {
		t.Errorf("expected fallback config on corrupted file")
	}

	// Detect hotspot interface
	iface := detectHotspotInterface()
	t.Logf("detected hotspot interface: %s", iface)
}

func TestIsValidIface(t *testing.T) {
	valid := []string{
		"wlan0",
		"wlan1",
		"ap0",
		"softap0",
		"rndis0",
		"usb0",
		"eth0",
		"rmnet_data0",
		"br-lan",
		"wlan0.1",
		"abcdefghijklmno", // 15 chars (max IFNAMSIZ-1)
	}
	for _, iface := range valid {
		if !isValidIface(iface) {
			t.Errorf("expected iface %q to be valid", iface)
		}
	}

	invalid := []string{
		"",
		"abcdefghijklmnop", // 16 chars
		"wlan0; id",
		"wlan0$(whoami)",
		"a/b",
		"wlan 0",
		"wlan0\nid",
		"wlan0|sh",
		"wlan0&&id",
		"`id`",
	}
	for _, iface := range invalid {
		if isValidIface(iface) {
			t.Errorf("expected iface %q to be invalid", iface)
		}
	}
}

func TestRejectInvalidIface(t *testing.T) {
	tempDir := t.TempDir()
	t.Setenv("BFR_DATA_DIR", tempDir)

	mgr := newManager()
	mgr.dataPath = filepath.Join(tempDir, "qos.json")

	cfg := &QoSConfig{
		Enabled:        true,
		Engine:         "tc",
		GlobalDownload: 50,
		GlobalUpload:   20,
	}

	badIfaces := []string{
		"wlan0; id",
		"$(whoami)",
		"a/b",
		"wlan 0",
		"abcdefghijklmnop",
	}

	for _, iface := range badIfaces {
		if err := mgr.ApplyQoSOnInterface(cfg, iface); err == nil || !strings.Contains(err.Error(), "invalid network interface name") {
			t.Errorf("ApplyQoSOnInterface(%q): expected invalid interface error, got %v", iface, err)
		}
		var count int
		if err := mgr.applyTCHTB(iface, cfg, &count); err == nil || !strings.Contains(err.Error(), "invalid network interface name") {
			t.Errorf("applyTCHTB(%q): expected invalid interface error, got %v", iface, err)
		}
		if err := mgr.applyIPTablesMangle(iface, cfg, &count); err == nil || !strings.Contains(err.Error(), "invalid network interface name") {
			t.Errorf("applyIPTablesMangle(%q): expected invalid interface error, got %v", iface, err)
		}
		if count != 0 {
			t.Errorf("expected rulesCount to remain 0 for invalid iface %q, got %d", iface, count)
		}
	}

	// Ensure OnTetheringChanged ignores invalid interface names cleanly.
	mgr.detectedIface = "ap0"
	mgr.OnTetheringChanged("wlan0; id")
	if mgr.detectedIface != "ap0" {
		t.Errorf("expected detectedIface to remain 'ap0', got %q", mgr.detectedIface)
	}
}

func TestHashlimitIPName(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"192.168.1.10", "192_168_1_10"},
		{"2001:db8::1", "2001_db8__1"},
		{"fe80::1ff:fe23:4567:890a", "fe80__1ff_fe23_4567_890a"},
	}
	for _, tc := range cases {
		if got := hashlimitIPName(tc.in); got != tc.want {
			t.Errorf("hashlimitIPName(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}
