package proxy_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"bfr-webui-go/internal/proxy"
)

func TestResolvePackageUIDsAcrossAndroidUsers(t *testing.T) {
	tempDir := t.TempDir()
	t.Setenv("BFR_BOX_BASE", tempDir)

	pkgsFile := filepath.Join(tempDir, "packages.list")
	content := strings.Join([]string{
		"com.termux 10234 0 /data/user/0/com.termux default:targetSdkVersion=28 3003",
		"com.google.android.youtube 10188 0 /data/user/0/com.google.android.youtube default 3003",
		"org.telegram.messenger 10301 0 /data/user/0/org.telegram.messenger default 3003",
	}, "\n")
	if err := os.WriteFile(pkgsFile, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write fake packages.list: %v", err)
	}

	uids, err := proxy.ResolvePackageUIDs([]string{
		"com.termux",
		"10:com.google.android.youtube", // work profile user 10 -> 10*100000 + 10188 = 1010188
		"999:org.telegram.messenger",    // clone profile user 999 -> 999*100000 + 10301 = 99910301
	}, pkgsFile)
	if err != nil {
		t.Fatalf("ResolvePackageUIDs failed: %v", err)
	}

	want := []int{10234, 1010188, 99910301}
	if len(uids) != len(want) {
		t.Fatalf("expected %d UIDs, got %v", len(want), uids)
	}
	for i, w := range want {
		if uids[i] != w {
			t.Errorf("uid[%d] = %d, want %d", i, uids[i], w)
		}
	}
}

func TestPrepareCoreConfigAllEngines(t *testing.T) {
	tempDir := t.TempDir()
	t.Setenv("BFR_BOX_BASE", tempDir)

	settings := proxy.BoxSettings{
		TproxyPort:  "9898",
		RedirPort:   "9797",
		NetworkMode: "mixed",
		IPv6:        true,
	}
	appCfg := proxy.AppProxyConfig{
		Mode:     "blacklist",
		Packages: []string{"0:com.termux", "com.android.chrome"},
	}

	// 1. Mihomo / Clash YAML config preparation
	mihomoSpec, _ := proxy.LookupCoreSpec("mihomo", "")
	mihomoCfgPath, err := proxy.PrepareCoreConfig(mihomoSpec, settings, appCfg)
	if err != nil {
		t.Fatalf("PrepareCoreConfig(mihomo) failed: %v", err)
	}
	mihomoData, _ := os.ReadFile(mihomoCfgPath)
	mihomoText := string(mihomoData)
	if !strings.Contains(mihomoText, "tproxy-port: 9898") || !strings.Contains(mihomoText, "redir-port: 9797") {
		t.Errorf("mihomo config missing synced ports:\n%s", mihomoText)
	}
	if !strings.Contains(mihomoText, "enable: true") {
		t.Errorf("expected tun.enable: true in mixed mode:\n%s", mihomoText)
	}
	if !strings.Contains(mihomoText, "enhanced-mode: redir-host") {
		t.Errorf("expected fake-ip to switch to redir-host when package filters are active:\n%s", mihomoText)
	}

	// 2. sing-box JSON config preparation (mixed mode -> redirect + tun with exclude_package)
	singSpec, _ := proxy.LookupCoreSpec("sing-box", "")
	singCfgPath, err := proxy.PrepareCoreConfig(singSpec, settings, appCfg)
	if err != nil {
		t.Fatalf("PrepareCoreConfig(sing-box) failed: %v", err)
	}
	singData, _ := os.ReadFile(singCfgPath)
	singText := string(singData)
	if !strings.Contains(singText, `"type": "tun"`) || !strings.Contains(singText, `"exclude_package"`) || !strings.Contains(singText, `"com.termux"`) {
		t.Errorf("sing-box config missing tun or exclude_package:\n%s", singText)
	}

	// 3. Xray & v2fly TPROXY config preparation
	settings.NetworkMode = "tproxy"
	settings.TproxyPort = "9999"
	xraySpec, _ := proxy.LookupCoreSpec("xray", "")
	xrayCfgPath, err := proxy.PrepareCoreConfig(xraySpec, settings, appCfg)
	if err != nil {
		t.Fatalf("PrepareCoreConfig(xray) failed: %v", err)
	}
	xrayData, _ := os.ReadFile(xrayCfgPath)
	if !strings.Contains(string(xrayData), `"port": 9999`) {
		t.Errorf("expected xray dokodemo-door port synced to 9999:\n%s", string(xrayData))
	}

	// 4. Hysteria YAML config preparation
	hystSpec, _ := proxy.LookupCoreSpec("hysteria", "")
	hystCfgPath, err := proxy.PrepareCoreConfig(hystSpec, settings, appCfg)
	if err != nil {
		t.Fatalf("PrepareCoreConfig(hysteria) failed: %v", err)
	}
	hystData, _ := os.ReadFile(hystCfgPath)
	if !strings.Contains(string(hystData), "listen: :9999") {
		t.Errorf("expected hysteria tproxy port synced to 9999:\n%s", string(hystData))
	}
}

func TestBuildFirewallCommandsAllModes(t *testing.T) {
	baseIn := proxy.FirewallPlanInput{
		Core:         proxy.CoreMihomo,
		IPv6:         true,
		TProxyPort:   "9898",
		RedirPort:    "9797",
		Quic:         "disable",
		FilterMode:   "blacklist",
		UIDs:         []int{10234},
		GIDs:         []int{3003},
		AllowIfaces:  []string{"ap+", "wlan+"},
		IgnoreIfaces: []string{"rmnet_data+"},
		TUNDevice:    "meta",
		DNSPort:      "1053",
		FakeIPRange:  "198.18.0.1/16",
	}

	joinCmds := func(cmds [][]string) string {
		var lines []string
		for _, c := range cmds {
			lines = append(lines, strings.Join(c, " "))
		}
		return strings.Join(lines, "\n")
	}

	// 1. TPROXY mode
	tproxyIn := baseIn
	tproxyIn.Mode = proxy.ModeTProxy
	tproxyScript := joinCmds(proxy.BuildFirewallEnableCommands(tproxyIn))
	for _, needle := range []string{
		"ip rule add fwmark 33554432/33554432 table 20241",
		"ip -6 rule add fwmark 33554432/33554432 table 20241",
		"iptables -w 100 -t mangle -A BFR_BOX_LOCAL -m owner --uid-owner 10234 -j RETURN",
		"iptables -w 100 -t mangle -A BFR_BOX_EXTERNAL -p tcp -i ap+ -j TPROXY --on-port 9898 --tproxy-mark 33554432/33554432",
		"iptables -w 100 -A OUTPUT -p udp -m multiport --dport 443,80 -j REJECT",
		"iptables -w 100 -t nat -I PREROUTING -j BFR_CLASH_DNS_EXTERNAL",
	} {
		if !strings.Contains(tproxyScript, needle) {
			t.Errorf("TPROXY firewall plan missing expected command %q", needle)
		}
	}

	// 2. REDIRECT mode
	redirIn := baseIn
	redirIn.Mode = proxy.ModeRedirect
	redirScript := joinCmds(proxy.BuildFirewallEnableCommands(redirIn))
	if !strings.Contains(redirScript, "iptables -w 100 -t nat -A BFR_BOX_LOCAL -p tcp -j REDIRECT --to-ports 9797") {
		t.Errorf("REDIRECT firewall plan missing nat REDIRECT rule")
	}

	// 3. MIXED mode (Redirect TCP + TUN UDP)
	mixedIn := baseIn
	mixedIn.Mode = proxy.ModeMixed
	mixedScript := joinCmds(proxy.BuildFirewallEnableCommands(mixedIn))
	if !strings.Contains(mixedScript, "iptables -w 100 -I FORWARD -i meta -j ACCEPT") ||
		!strings.Contains(mixedScript, "iptables -w 100 -t nat -A BFR_BOX_LOCAL -p tcp -j REDIRECT --to-ports 9797") {
		t.Errorf("MIXED firewall plan missing TUN FORWARD or nat REDIRECT rule")
	}

	// 4. ENHANCE mode (Redirect TCP + TPROXY UDP)
	enhIn := baseIn
	enhIn.Mode = proxy.ModeEnhance
	enhScript := joinCmds(proxy.BuildFirewallEnableCommands(enhIn))
	if !strings.Contains(enhScript, "iptables -w 100 -t nat -A BFR_BOX_LOCAL -p tcp -j REDIRECT --to-ports 9797") ||
		!strings.Contains(enhScript, "iptables -w 100 -t mangle -A BFR_BOX_LOCAL -p udp -j MARK --set-xmark 33554432/33554432") {
		t.Errorf("ENHANCE firewall plan missing TCP redirect or UDP tproxy mark rule")
	}

	// 5. TUN mode
	tunIn := baseIn
	tunIn.Mode = proxy.ModeTUN
	tunScript := joinCmds(proxy.BuildFirewallEnableCommands(tunIn))
	if !strings.Contains(tunScript, "iptables -w 100 -I FORWARD -i meta -j ACCEPT") {
		t.Errorf("TUN firewall plan missing FORWARD rule")
	}

	// 6. Disable / Cleanup sequence
	disableScript := joinCmds(proxy.BuildFirewallDisableCommands("9898", "9797", "meta", "198.18.0.1/16"))
	if !strings.Contains(disableScript, "ip rule del fwmark 33554432/33554432 table 20241") ||
		!strings.Contains(disableScript, "iptables -w 100 -t mangle -X BFR_BOX_EXTERNAL") ||
		strings.Contains(disableScript, "ip rule del pref 100") ||
		strings.Contains(disableScript, "route flush table") {
		t.Errorf("Disable firewall plan must only remove BFR-namespaced chains and the dedicated policy rule/table")
	}
}
