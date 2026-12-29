package proxy

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

const packagesListPath = "/data/system/packages.list"

// Prefix all generated chains with BFR so firewall state is namespaced to this app.
// Keep names under the iptables 28-character limit.
const (
	bfrChainExternal    = "BFR_BOX_EXTERNAL"
	bfrChainLocal       = "BFR_BOX_LOCAL"
	bfrChainDivert      = "BFR_DIVERT"
	bfrChainLocalV4     = "BFR_LOCAL_IP_V4"
	bfrChainLocalV6     = "BFR_LOCAL_IP_V6"
	bfrChainDNSExternal = "BFR_CLASH_DNS_EXTERNAL"
	bfrChainDNSLocal    = "BFR_CLASH_DNS_LOCAL"
)

func bfrChainName(name string) string {
	switch name {
	case "BOX_EXTERNAL":
		return bfrChainExternal
	case "BOX_LOCAL":
		return bfrChainLocal
	case "DIVERT":
		return bfrChainDivert
	case "LOCAL_IP_V4":
		return bfrChainLocalV4
	case "LOCAL_IP_V6":
		return bfrChainLocalV6
	case "CLASH_DNS_EXTERNAL":
		return bfrChainDNSExternal
	case "CLASH_DNS_LOCAL":
		return bfrChainDNSLocal
	default:
		return name
	}
}

// ResolvePackageUIDs translates Box package entries ("com.app" or "10:com.app") into numeric Android UIDs
// using /data/system/packages.list (user * 100000 + appId), matching box.iptables:find_packages_uid.
func ResolvePackageUIDs(packages []string, systemPackagesFile string) ([]int, error) {
	if systemPackagesFile == "" {
		systemPackagesFile = packagesListPath
	}
	data, err := os.ReadFile(systemPackagesFile)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}

	appIDByPkg := make(map[string]int)
	scanner := bufio.NewScanner(strings.NewReader(string(data)))
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) < 2 {
			continue
		}
		if appID, err := strconv.Atoi(fields[1]); err == nil && appID > 0 {
			appIDByPkg[fields[0]] = appID
		}
	}

	seen := make(map[int]bool)
	var uids []int
	for _, rawEntry := range packages {
		entry := strings.TrimSpace(rawEntry)
		if entry == "" {
			continue
		}
		userID := 0
		pkgName := entry
		if idx := strings.IndexByte(entry, ':'); idx >= 0 {
			if u, err := strconv.Atoi(entry[:idx]); err == nil && u >= 0 {
				userID = u
			}
			pkgName = entry[idx+1:]
		}
		appID, ok := appIDByPkg[pkgName]
		if !ok {
			continue
		}
		uid := userID*100000 + appID
		if !seen[uid] {
			seen[uid] = true
			uids = append(uids, uid)
		}
	}

	// Write uid.list for compatibility with any external Box tools reading run/uid.list.
	uidListPath := filepath.Join(GetBoxBasePath(), "run", "uid.list")
	if err := os.MkdirAll(filepath.Dir(uidListPath), 0755); err == nil {
		var lines []string
		for _, u := range uids {
			lines = append(lines, strconv.Itoa(u))
		}
		_ = os.WriteFile(uidListPath, []byte(strings.Join(lines, "\n")), 0644)
	}

	return uids, nil
}

// LoadGIDList reads numeric group IDs from /data/adb/box/gid.list.cfg if present.
func LoadGIDList() []int {
	path := filepath.Join(GetBoxBasePath(), "gid.list.cfg")
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	var gids []int
	scanner := bufio.NewScanner(strings.NewReader(string(data)))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		for _, field := range strings.Fields(line) {
			if gid, err := strconv.Atoi(field); err == nil && gid >= 0 {
				gids = append(gids, gid)
			}
		}
	}
	return gids
}

// ParseInterfaceFilters splits ap.list.cfg entries into allowed and ignored interface prefixes.
func ParseInterfaceFilters(hotspotCfg HotspotProxyConfig) (allowList []string, ignoreList []string) {
	if !hotspotCfg.ProxyHotspot {
		return nil, nil
	}
	for _, raw := range hotspotCfg.ApList {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) >= 2 && strings.EqualFold(fields[0], "allow") {
			allowList = append(allowList, fields[1])
		} else if len(fields) >= 2 && strings.EqualFold(fields[0], "ignore") {
			ignoreList = append(ignoreList, fields[1])
		} else {
			allowList = append(allowList, fields[0])
		}
	}
	return allowList, ignoreList
}

var (
	reClashDevice  = regexp.MustCompile(`(?m)^\s*device:\s*([^\s#]+)`)
	reClashFakeIP  = regexp.MustCompile(`(?m)^\s*fake-ip-range:\s*([^\s#]+)`)
	reClashDNSPort = regexp.MustCompile(`(?m)^\s*listen:\s*[^:\n]+:([0-9]+)`)
)

func detectConfiguredTUNDevice(spec CoreSpec, cfgPath string) string {
	data, err := os.ReadFile(cfgPath)
	if err != nil {
		if spec.ID == CoreSingBox {
			return "tun0"
		}
		return "meta"
	}

	switch spec.ID {
	case CoreMihomo, CoreClash:
		if m := reClashDevice.FindSubmatch(data); len(m) == 2 {
			return strings.Trim(string(m[1]), `"'`)
		}
		return "meta"
	case CoreSingBox:
		var doc map[string]interface{}
		if err := json.Unmarshal(data, &doc); err == nil {
			if inbounds, ok := doc["inbounds"].([]interface{}); ok {
				for _, item := range inbounds {
					if ib, ok := item.(map[string]interface{}); ok && ib["type"] == "tun" {
						if ifName, ok := ib["interface_name"].(string); ok && ifName != "" {
							return ifName
						}
					}
				}
			}
		}
		return "tun0"
	default:
		return "tun0"
	}
}

func detectClashDNSAndFakeIP(spec CoreSpec, cfgPath string) (dnsPort string, fakeIPRange string) {
	dnsPort = "1053"
	fakeIPRange = "198.18.0.1/16"
	data, err := os.ReadFile(cfgPath)
	if err != nil {
		return dnsPort, fakeIPRange
	}
	if spec.ID == CoreMihomo || spec.ID == CoreClash {
		if m := reClashDNSPort.FindSubmatch(data); len(m) == 2 {
			dnsPort = string(m[1])
		}
		if m := reClashFakeIP.FindSubmatch(data); len(m) == 2 {
			fakeIPRange = strings.Trim(string(m[1]), `"'`)
		}
	}
	return dnsPort, fakeIPRange
}

// EnableTransparentFirewall applies Box-compatible transparent proxy rules in Go for the configured mode.
func EnableTransparentFirewall(settings BoxSettings, spec CoreSpec) error {
	if _, _, err := ValidateCoreNetworkMode(settings.BinName, settings.XClashOption, settings.NetworkMode); err != nil {
		return err
	}

	// Always clean previous Box chains first so apply is idempotent.
	_ = DisableTransparentFirewall(settings)

	appCfg, _ := LoadAppProxyConfig()
	uids, _ := ResolvePackageUIDs(appCfg.Packages, "")
	gids := LoadGIDList()
	hotspotCfg, _ := LoadHotspotProxyConfig()
	allowIfaces, ignoreIfaces := ParseInterfaceFilters(hotspotCfg)
	cfgPath, _ := ResolveCoreConfigPath(spec)
	tunDev := detectConfiguredTUNDevice(spec, cfgPath)
	dnsPort, fakeIP := detectClashDNSAndFakeIP(spec, cfgPath)

	mode := NetworkMode(strings.ToLower(strings.TrimSpace(settings.NetworkMode)))
	tproxyPort := strconv.Itoa(parsePortOrDefault(settings.TproxyPort, 9898))
	redirPort := strconv.Itoa(parsePortOrDefault(settings.RedirPort, 9797))

	cmds := BuildFirewallEnableCommands(FirewallPlanInput{
		Core:         spec.ID,
		Mode:         mode,
		IPv6:         settings.IPv6,
		TProxyPort:   tproxyPort,
		RedirPort:    redirPort,
		Quic:         settings.Quic,
		FilterMode:   appCfg.Mode,
		UIDs:         uids,
		GIDs:         gids,
		AllowIfaces:  allowIfaces,
		IgnoreIfaces: ignoreIfaces,
		TUNDevice:    tunDev,
		DNSPort:      dnsPort,
		FakeIPRange:  fakeIP,
	})

	for _, c := range cmds {
		if out, err := runPrivilegedCmd(c[0], c[1:]...); err != nil {
			// Best-effort for non-critical sysctl/chain creation, fail on primary rule errors
			if isBestEffortFirewallCommand(c) {
				continue
			}
			return fmt.Errorf("command %q failed: %v (%s)", strings.Join(c, " "), err, strings.TrimSpace(string(out)))
		}
	}
	return nil
}

// DisableTransparentFirewall removes all Box transparent proxy iptables/ip6tables chains and policy routes.
func DisableTransparentFirewall(settings BoxSettings) error {
	spec, _ := LookupCoreSpec(settings.BinName, settings.XClashOption)
	cfgPath, _ := ResolveCoreConfigPath(spec)
	tunDev := detectConfiguredTUNDevice(spec, cfgPath)
	_, fakeIP := detectClashDNSAndFakeIP(spec, cfgPath)
	tproxyPort := strconv.Itoa(parsePortOrDefault(settings.TproxyPort, 9898))
	redirPort := strconv.Itoa(parsePortOrDefault(settings.RedirPort, 9797))

	cmds := BuildFirewallDisableCommands(tproxyPort, redirPort, tunDev, fakeIP)
	for _, c := range cmds {
		_, _ = runPrivilegedCmd(c[0], c[1:]...)
	}
	return nil
}

// RenewTransparentFirewall refreshes active transparent proxy firewall rules.
func RenewTransparentFirewall() error {
	settings, _ := LoadBoxSettings()
	spec, ok := LookupCoreSpec(settings.BinName, settings.XClashOption)
	if !ok {
		return fmt.Errorf("unknown core %q", settings.BinName)
	}
	if err := EnableTransparentFirewall(settings, spec); err != nil {
		return err
	}
	st := LoadRuntimeState()
	st.FirewallEnabled = true
	saveRuntimeState(st)
	return nil
}
