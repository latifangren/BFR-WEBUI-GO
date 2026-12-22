package proxy_test

import (
	"testing"
	"time"

	"bfr-webui-go/internal/proxy"
)

func TestSaveLoadScheduledAndNetworkSettings(t *testing.T) {
	tempDir := t.TempDir()
	t.Setenv("BFR_BOX_BASE", tempDir)
	settings := proxy.BoxSettings{
		BinName: "mihomo", NetworkMode: "tproxy", XClashOption: "mihomo",
		RunCrontab: true, UpdateGeo: true, UpdateSubscription: true,
		UpdateInterval: "0 */6 * * *", EnableNetworkServiceControl: true,
		UseModuleOnWiFiDisconnect: true, UseModuleOnWiFi: true,
		UseSSIDMatching: true, WiFiListMode: "whitelist", WiFiSSIDs: []string{"Home Wifi", "Office"},
	}
	if err := proxy.SaveBoxSettings(settings); err != nil { t.Fatalf("SaveBoxSettings failed: %v", err) }
	got, err := proxy.LoadBoxSettings()
	if err != nil { t.Fatalf("LoadBoxSettings failed: %v", err) }
	if !got.RunCrontab || !got.UpdateGeo || !got.UpdateSubscription || got.UpdateInterval != settings.UpdateInterval { t.Errorf("scheduled update settings not preserved: %+v", got) }
	if !got.EnableNetworkServiceControl || !got.UseModuleOnWiFi || !got.UseSSIDMatching || got.WiFiListMode != "whitelist" { t.Errorf("network settings not preserved: %+v", got) }
	if len(got.WiFiSSIDs) != 2 || got.WiFiSSIDs[0] != "Home Wifi" { t.Errorf("SSID list not preserved: %#v", got.WiFiSSIDs) }
}

func TestCronMatches(t *testing.T) {
	cases := []struct {
		expr string
		at   time.Time
		want bool
	}{
		{"0 0,6,12,18 * * *", time.Date(2026, 1, 2, 6, 0, 0, 0, time.UTC), true},
		{"*/15 8-10 * * 1-5", time.Date(2026, 1, 5, 9, 30, 0, 0, time.UTC), true},
		{"*/15 8-10 * * 1-5", time.Date(2026, 1, 4, 9, 30, 0, 0, time.UTC), false},
		{"bad", time.Now(), false},
	}
	for _, tc := range cases {
		if got := proxy.CronMatches(tc.expr, tc.at); got != tc.want {
			t.Errorf("CronMatches(%q, %s) = %t, want %t", tc.expr, tc.at, got, tc.want)
		}
	}
}

func TestEvaluateNetworkPolicy(t *testing.T) {
	settings := proxy.BoxSettings{EnableNetworkServiceControl: true, UseModuleOnWiFiDisconnect: true, UseModuleOnWiFi: false}
	if run, _ := proxy.EvaluateNetworkPolicy(settings, proxy.NetworkState{Transport: "cellular", Connected: true}); !run {
		t.Fatal("expected proxy to run when Wi-Fi is disconnected")
	}
	if run, _ := proxy.EvaluateNetworkPolicy(settings, proxy.NetworkState{Transport: "wifi", Connected: true, SSID: "home"}); run {
		t.Fatal("expected proxy to stop on Wi-Fi with use_module_on_wifi=false")
	}
	settings.UseModuleOnWiFi = true
	settings.UseSSIDMatching = true
	settings.WiFiListMode = "blacklist"
	settings.WiFiSSIDs = []string{"trusted-home"}
	if run, _ := proxy.EvaluateNetworkPolicy(settings, proxy.NetworkState{Transport: "wifi", Connected: true, SSID: "trusted-home"}); run {
		t.Fatal("expected blacklist match to pause proxy")
	}
	if run, _ := proxy.EvaluateNetworkPolicy(settings, proxy.NetworkState{Transport: "wifi", Connected: true, SSID: "guest"}); !run {
		t.Fatal("expected unmatched SSID to keep proxy running in blacklist mode")
	}
	settings.WiFiListMode = "whitelist"
	if run, _ := proxy.EvaluateNetworkPolicy(settings, proxy.NetworkState{Transport: "wifi", Connected: true, SSID: "guest"}); run {
		t.Fatal("expected unmatched SSID to pause proxy in whitelist mode")
	}
}

func TestClassifyInterfaceAndSSID(t *testing.T) {
	cases := map[string]string{"wlan0": "wifi", "swlan0": "wifi", "rmnet_data0": "cellular", "ccmni0": "cellular", "eth0": "ethernet", "rndis0": "ethernet", "tun0": "other"}
	for iface, want := range cases {
		if got := proxy.ClassifyInterface(iface); got != want {
			t.Errorf("classifyInterface(%q)=%q want %q", iface, got, want)
		}
	}
	if got := proxy.ParseWiFiSSID(`WifiInfo: SSID: "Home Wifi", BSSID: aa:bb`); got != "Home Wifi" {
		t.Errorf("parseWiFiSSID returned %q", got)
	}
}
