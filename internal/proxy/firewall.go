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

const (
	boxFwMark        = "33554432/33554432"
	boxRouteTable    = "20241"
	boxRoutePref     = "100"
	boxOwnerUID      = "0"
	boxOwnerGID          = "3005" // net_admin on Android
	bfrFirewallComment   = "BFR-WEBUI-GO"
	packagesListPath     = "/data/system/packages.list"
)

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

var defaultIntranetV4 = []string{
	"0.0.0.0/8",
	"10.0.0.0/8",
	"100.64.0.0/10",
	"127.0.0.0/8",
	"169.254.0.0/16",
	"172.16.0.0/12",
	"192.0.0.0/24",
	"192.0.2.0/24",
	"192.88.99.0/24",
	"192.168.0.0/16",
	"198.51.100.0/24",
	"203.0.113.0/24",
	"224.0.0.0/4",
	"240.0.0.0/4",
	"255.0.0.0/4",
	"255.255.255.0/24",
	"255.255.255.255/32",
}

var defaultIntranetV6 = []string{
	"::/128",
	"::1/128",
	"::ffff:0:0/96",
	"100::/64",
	"64:ff9b::/96",
	"2001::/32",
	"2001:10::/28",
	"2001:20::/28",
	"2001:db8::/32",
	"2002::/16",
	"fc00::/7",
	"fe80::/10",
	"ff00::/8",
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

// FirewallPlanInput contains the resolved parameters needed to build deterministic firewall commands.
type FirewallPlanInput struct {
	Core         CoreID
	Mode         NetworkMode
	IPv6         bool
	TProxyPort   string
	RedirPort    string
	Quic         string
	FilterMode   string // "blacklist" or "whitelist"
	UIDs         []int
	GIDs         []int
	AllowIfaces  []string
	IgnoreIfaces []string
	TUNDevice    string
	DNSPort      string
	FakeIPRange  string
}

// BuildFirewallEnableCommands returns the ordered command list that implements box.iptables enable.
func BuildFirewallEnableCommands(in FirewallPlanInput) [][]string {
	var cmds [][]string
	add := func(args ...string) {
		cmds = append(cmds, args)
	}

	// Routing changes are applied only through the dedicated BFR policy table below.

	switch in.Mode {
	case ModeTUN:
		tun := in.TUNDevice
		if tun == "" {
			tun = "meta"
		}
		for _, bin := range familyBins(in.IPv6) {
			add(bin, "-w", "100", "-I", "FORWARD", "-i", tun, "-j", "ACCEPT")
			add(bin, "-w", "100", "-I", "FORWARD", "-o", tun, "-j", "ACCEPT")
		}

	case ModeRedirect:
		for _, fam := range families(in.IPv6) {
			cmds = append(cmds, buildRedirectCommands(fam, in)...)
		}

	case ModeTProxy:
		for _, fam := range families(in.IPv6) {
			cmds = append(cmds, buildTProxyCommands(fam, in)...)
		}

	case ModeMixed:
		tun := in.TUNDevice
		if tun == "" {
			tun = "meta"
		}
		for _, fam := range families(in.IPv6) {
			add(fam.iptBin, "-w", "100", "-I", "FORWARD", "-i", tun, "-j", "ACCEPT")
			add(fam.iptBin, "-w", "100", "-I", "FORWARD", "-o", tun, "-j", "ACCEPT")
			cmds = append(cmds, buildRedirectCommands(fam, in)...)
		}

	case ModeEnhance:
		for _, fam := range families(in.IPv6) {
			cmds = append(cmds, buildRedirectCommands(fam, in)...)
			cmds = append(cmds, buildTProxyCommands(fam, in)...)
		}
	}

	return cmds
}

type ipFamilySpec struct {
	isV6       bool
	iptBin     string
	ipArgs     []string
	loopback   string
	localChain string
	intranet   []string
}

func families(enableIPv6 bool) []ipFamilySpec {
	v4 := ipFamilySpec{
		isV6:       false,
		iptBin:     "iptables",
		ipArgs:     []string{"ip"},
		loopback:   "127.0.0.1",
		localChain: "LOCAL_IP_V4",
		intranet:   defaultIntranetV4,
	}
	if !enableIPv6 {
		return []ipFamilySpec{v4}
	}
	v6 := ipFamilySpec{
		isV6:       true,
		iptBin:     "ip6tables",
		ipArgs:     []string{"ip", "-6"},
		loopback:   "::1",
		localChain: "LOCAL_IP_V6",
		intranet:   defaultIntranetV6,
	}
	return []ipFamilySpec{v4, v6}
}

func familyBins(enableIPv6 bool) []string {
	if enableIPv6 {
		return []string{"iptables", "ip6tables"}
	}
	return []string{"iptables"}
}

func firewallChain(name string) string {
	return bfrChainName(name)
}

func buildRedirectCommands(fam ipFamilySpec, in FirewallPlanInput) [][]string {
	var cmds [][]string
	ipt := func(args ...string) {
		for i := range args {
			args[i] = firewallChain(args[i])
		}
		full := append([]string{fam.iptBin, "-w", "100"}, args...)
		cmds = append(cmds, full)
	}

	if !fam.isV6 {
		ipt("-t", "nat", "-N", "BOX_EXTERNAL")
		ipt("-t", "nat", "-F", "BOX_EXTERNAL")
		ipt("-t", "nat", "-N", "BOX_LOCAL")
		ipt("-t", "nat", "-F", "BOX_LOCAL")
		ipt("-t", "nat", "-N", fam.localChain)
		ipt("-t", "nat", "-F", fam.localChain)

		for _, subnet := range fam.intranet {
			ipt("-t", "nat", "-A", "BOX_EXTERNAL", "-d", subnet, "-j", "RETURN")
			ipt("-t", "nat", "-A", "BOX_LOCAL", "-d", subnet, "-j", "RETURN")
		}
		ipt("-t", "nat", "-A", "BOX_EXTERNAL", "-j", fam.localChain)
		ipt("-t", "nat", "-A", "BOX_LOCAL", "-j", fam.localChain)

		// Avoid loop from core owner
		ipt("-t", "nat", "-A", "BOX_LOCAL", "-m", "owner", "--uid-owner", boxOwnerUID, "--gid-owner", boxOwnerGID, "-j", "RETURN")

		for _, iface := range in.IgnoreIfaces {
			ipt("-t", "nat", "-A", "BOX_LOCAL", "-o", iface, "-j", "RETURN")
		}

		if in.Core == CoreMihomo || in.Core == CoreClash {
			ipt("-t", "nat", "-A", "BOX_EXTERNAL", "-p", "udp", "--dport", "53", "-j", "REDIRECT", "--to-ports", in.DNSPort)
			ipt("-t", "nat", "-A", "BOX_LOCAL", "-p", "udp", "--dport", "53", "-j", "REDIRECT", "--to-ports", in.DNSPort)
		}

		for _, iface := range in.AllowIfaces {
			ipt("-t", "nat", "-A", "BOX_EXTERNAL", "-p", "tcp", "-i", iface, "-j", "REDIRECT", "--to-ports", in.RedirPort)
		}

		isWhitelist := strings.EqualFold(in.FilterMode, "whitelist") || strings.EqualFold(in.FilterMode, "white")
		if isWhitelist {
			if len(in.UIDs) == 0 && len(in.GIDs) == 0 {
				ipt("-t", "nat", "-A", "BOX_LOCAL", "-p", "tcp", "-j", "REDIRECT", "--to-ports", in.RedirPort)
			} else {
				for _, uid := range in.UIDs {
					ipt("-t", "nat", "-A", "BOX_LOCAL", "-p", "tcp", "-m", "owner", "--uid-owner", strconv.Itoa(uid), "-j", "REDIRECT", "--to-ports", in.RedirPort)
				}
				for _, gid := range in.GIDs {
					ipt("-t", "nat", "-A", "BOX_LOCAL", "-p", "tcp", "-m", "owner", "--gid-owner", strconv.Itoa(gid), "-j", "REDIRECT", "--to-ports", in.RedirPort)
				}
				ipt("-t", "nat", "-A", "BOX_LOCAL", "-p", "tcp", "-m", "owner", "--uid-owner", "0", "-j", "REDIRECT", "--to-ports", in.RedirPort)
				ipt("-t", "nat", "-A", "BOX_LOCAL", "-p", "tcp", "-m", "owner", "--uid-owner", "1052", "-j", "REDIRECT", "--to-ports", in.RedirPort)
			}
		} else {
			for _, uid := range in.UIDs {
				ipt("-t", "nat", "-A", "BOX_LOCAL", "-m", "owner", "--uid-owner", strconv.Itoa(uid), "-j", "RETURN")
			}
			for _, gid := range in.GIDs {
				ipt("-t", "nat", "-A", "BOX_LOCAL", "-m", "owner", "--gid-owner", strconv.Itoa(gid), "-j", "RETURN")
			}
			ipt("-t", "nat", "-A", "BOX_LOCAL", "-p", "tcp", "-j", "REDIRECT", "--to-ports", in.RedirPort)
		}

		ipt("-t", "nat", "-I", "PREROUTING", "-j", "BOX_EXTERNAL")
		ipt("-t", "nat", "-I", "OUTPUT", "-j", "BOX_LOCAL")
	}

	ipt("-A", "OUTPUT", "-d", fam.loopback, "-p", "tcp", "-m", "owner", "--uid-owner", boxOwnerUID, "--gid-owner", boxOwnerGID, "-m", "tcp", "--dport", in.RedirPort, "-m", "comment", "--comment", bfrFirewallComment, "-j", "REJECT")
	return cmds
}

func buildTProxyCommands(fam ipFamilySpec, in FirewallPlanInput) [][]string {
	var cmds [][]string
	ipt := func(args ...string) {
		for i := range args {
			args[i] = firewallChain(args[i])
		}
		full := append([]string{fam.iptBin, "-w", "100"}, args...)
		cmds = append(cmds, full)
	}

	// Policy routing table 2024
	cmds = append(cmds,
		append(append([]string{}, fam.ipArgs...), "rule", "add", "fwmark", boxFwMark, "table", boxRouteTable),
		append(append([]string{}, fam.ipArgs...), "route", "add", "local", "default", "dev", "lo", "table", boxRouteTable),
	)

	ipt("-t", "mangle", "-N", "BOX_EXTERNAL")
	ipt("-t", "mangle", "-F", "BOX_EXTERNAL")
	ipt("-t", "mangle", "-N", "BOX_LOCAL")
	ipt("-t", "mangle", "-F", "BOX_LOCAL")
	ipt("-t", "mangle", "-N", fam.localChain)
	ipt("-t", "mangle", "-F", fam.localChain)
	ipt("-t", "mangle", "-N", "DIVERT")
	ipt("-t", "mangle", "-F", "DIVERT")
	ipt("-t", "mangle", "-A", "DIVERT", "-j", "MARK", "--set-xmark", boxFwMark)
	ipt("-t", "mangle", "-A", "DIVERT", "-j", "ACCEPT")

	isEnhance := in.Mode == ModeEnhance
	if in.Core == CoreMihomo || in.Core == CoreClash || in.Core == CoreHysteria {
		if !isEnhance {
			ipt("-t", "mangle", "-A", "BOX_EXTERNAL", "-p", "tcp", "--dport", "53", "-j", "RETURN")
		}
		ipt("-t", "mangle", "-A", "BOX_EXTERNAL", "-p", "udp", "--dport", "53", "-j", "RETURN")
	} else {
		if !isEnhance {
			ipt("-t", "mangle", "-A", "BOX_EXTERNAL", "-p", "tcp", "--dport", "53", "-j", "TPROXY", "--on-port", in.TProxyPort, "--tproxy-mark", boxFwMark)
		}
		ipt("-t", "mangle", "-A", "BOX_EXTERNAL", "-p", "udp", "--dport", "53", "-j", "TPROXY", "--on-port", in.TProxyPort, "--tproxy-mark", boxFwMark)
	}

	for _, subnet := range fam.intranet {
		ipt("-t", "mangle", "-A", "BOX_EXTERNAL", "-d", subnet, "-j", "RETURN")
		ipt("-t", "mangle", "-A", "BOX_LOCAL", "-d", subnet, "-j", "RETURN")
	}
	ipt("-t", "mangle", "-A", "BOX_EXTERNAL", "-j", fam.localChain)
	ipt("-t", "mangle", "-A", "BOX_LOCAL", "-j", fam.localChain)

	// Loop avoidance for core owner
	ipt("-t", "mangle", "-A", "BOX_LOCAL", "-m", "owner", "--uid-owner", boxOwnerUID, "--gid-owner", boxOwnerGID, "-j", "RETURN")

	for _, iface := range in.IgnoreIfaces {
		ipt("-t", "mangle", "-A", "BOX_LOCAL", "-o", iface, "-j", "RETURN")
	}

	// External / hotspot interfaces
	if !isEnhance {
		ipt("-t", "mangle", "-A", "BOX_EXTERNAL", "-p", "tcp", "-i", "lo", "-j", "TPROXY", "--on-port", in.TProxyPort, "--tproxy-mark", boxFwMark)
	}
	ipt("-t", "mangle", "-A", "BOX_EXTERNAL", "-p", "udp", "-i", "lo", "-j", "TPROXY", "--on-port", in.TProxyPort, "--tproxy-mark", boxFwMark)

	for _, iface := range in.AllowIfaces {
		if !isEnhance {
			ipt("-t", "mangle", "-A", "BOX_EXTERNAL", "-p", "tcp", "-i", iface, "-j", "TPROXY", "--on-port", in.TProxyPort, "--tproxy-mark", boxFwMark)
		}
		ipt("-t", "mangle", "-A", "BOX_EXTERNAL", "-p", "udp", "-i", iface, "-j", "TPROXY", "--on-port", in.TProxyPort, "--tproxy-mark", boxFwMark)
	}

	// App UID / GID filtering in BOX_LOCAL
	isWhitelist := strings.EqualFold(in.FilterMode, "whitelist") || strings.EqualFold(in.FilterMode, "white")
	if isWhitelist {
		if len(in.UIDs) == 0 && len(in.GIDs) == 0 {
			if !isEnhance {
				ipt("-t", "mangle", "-A", "BOX_LOCAL", "-p", "tcp", "-j", "MARK", "--set-xmark", boxFwMark)
			}
			ipt("-t", "mangle", "-A", "BOX_LOCAL", "-p", "udp", "-j", "MARK", "--set-xmark", boxFwMark)
		} else {
			for _, uid := range in.UIDs {
				if !isEnhance {
					ipt("-t", "mangle", "-A", "BOX_LOCAL", "-p", "tcp", "-m", "owner", "--uid-owner", strconv.Itoa(uid), "-j", "MARK", "--set-xmark", boxFwMark)
				}
				ipt("-t", "mangle", "-A", "BOX_LOCAL", "-p", "udp", "-m", "owner", "--uid-owner", strconv.Itoa(uid), "-j", "MARK", "--set-xmark", boxFwMark)
			}
			for _, gid := range in.GIDs {
				if !isEnhance {
					ipt("-t", "mangle", "-A", "BOX_LOCAL", "-p", "tcp", "-m", "owner", "--gid-owner", strconv.Itoa(gid), "-j", "MARK", "--set-xmark", boxFwMark)
				}
				ipt("-t", "mangle", "-A", "BOX_LOCAL", "-p", "udp", "-m", "owner", "--gid-owner", strconv.Itoa(gid), "-j", "MARK", "--set-xmark", boxFwMark)
			}
			if !isEnhance {
				ipt("-t", "mangle", "-A", "BOX_LOCAL", "-p", "tcp", "-m", "owner", "--uid-owner", "0", "-j", "MARK", "--set-xmark", boxFwMark)
				ipt("-t", "mangle", "-A", "BOX_LOCAL", "-p", "tcp", "-m", "owner", "--uid-owner", "1052", "-j", "MARK", "--set-xmark", boxFwMark)
			}
			ipt("-t", "mangle", "-A", "BOX_LOCAL", "-p", "udp", "-m", "owner", "--uid-owner", "0", "-j", "MARK", "--set-xmark", boxFwMark)
			ipt("-t", "mangle", "-A", "BOX_LOCAL", "-p", "udp", "-m", "owner", "--uid-owner", "1052", "-j", "MARK", "--set-xmark", boxFwMark)
		}
	} else {
		for _, uid := range in.UIDs {
			ipt("-t", "mangle", "-A", "BOX_LOCAL", "-m", "owner", "--uid-owner", strconv.Itoa(uid), "-j", "RETURN")
		}
		for _, gid := range in.GIDs {
			ipt("-t", "mangle", "-A", "BOX_LOCAL", "-m", "owner", "--gid-owner", strconv.Itoa(gid), "-j", "RETURN")
		}
		if !isEnhance {
			ipt("-t", "mangle", "-A", "BOX_LOCAL", "-p", "tcp", "-j", "MARK", "--set-xmark", boxFwMark)
		}
		ipt("-t", "mangle", "-A", "BOX_LOCAL", "-p", "udp", "-j", "MARK", "--set-xmark", boxFwMark)
	}

	ipt("-t", "mangle", "-I", "PREROUTING", "-j", "BOX_EXTERNAL")
	ipt("-t", "mangle", "-I", "PREROUTING", "-p", "tcp", "-m", "socket", "-j", "DIVERT")
	ipt("-t", "mangle", "-I", "OUTPUT", "-j", "BOX_LOCAL")

	if strings.EqualFold(in.Quic, "disable") {
		ipt("-A", "OUTPUT", "-p", "udp", "-m", "multiport", "--dport", "443,80", "-j", "REJECT")
	}

	if !isEnhance {
		ipt("-A", "OUTPUT", "-d", fam.loopback, "-p", "tcp", "-m", "owner", "--uid-owner", boxOwnerUID, "--gid-owner", boxOwnerGID, "-m", "tcp", "--dport", in.TProxyPort, "-j", "REJECT")
	}

	if !fam.isV6 {
		if in.Core == CoreMihomo || in.Core == CoreClash {
			ipt("-t", "nat", "-N", "CLASH_DNS_EXTERNAL")
			ipt("-t", "nat", "-F", "CLASH_DNS_EXTERNAL")
			ipt("-t", "nat", "-A", "CLASH_DNS_EXTERNAL", "-p", "udp", "--dport", "53", "-j", "REDIRECT", "--to-ports", in.DNSPort)
			ipt("-t", "nat", "-I", "PREROUTING", "-j", "CLASH_DNS_EXTERNAL")

			ipt("-t", "nat", "-N", "CLASH_DNS_LOCAL")
			ipt("-t", "nat", "-F", "CLASH_DNS_LOCAL")
			ipt("-t", "nat", "-A", "CLASH_DNS_LOCAL", "-m", "owner", "--uid-owner", boxOwnerUID, "--gid-owner", boxOwnerGID, "-j", "RETURN")
			ipt("-t", "nat", "-A", "CLASH_DNS_LOCAL", "-p", "udp", "--dport", "53", "-j", "REDIRECT", "--to-ports", in.DNSPort)
			ipt("-t", "nat", "-I", "OUTPUT", "-j", "CLASH_DNS_LOCAL")
		}
		if (in.Core == CoreMihomo || in.Core == CoreClash || in.Core == CoreSingBox) && in.FakeIPRange != "" {
			ipt("-t", "nat", "-I", "OUTPUT", "-d", in.FakeIPRange, "-p", "icmp", "-j", "DNAT", "--to-destination", "127.0.0.1")
			ipt("-t", "nat", "-I", "PREROUTING", "-d", in.FakeIPRange, "-p", "icmp", "-j", "DNAT", "--to-destination", "127.0.0.1")
		}
	}

	return cmds
}

// BuildFirewallDisableCommands returns the cleanup sequence matching box.iptables:cleanup_iptables.
func BuildFirewallDisableCommands(tproxyPort, redirPort, tunDev, fakeIPRange string) [][]string {
	var cmds [][]string
	add := func(args ...string) {
		for i := range args {
			args[i] = firewallChain(args[i])
		}
		cmds = append(cmds, args)
	}
	if tunDev == "" {
		tunDev = "meta"
	}

	for _, fam := range families(true) {
		add(append(append([]string{}, fam.ipArgs...), "rule", "del", "fwmark", boxFwMark, "table", boxRouteTable)...)
		add(append(append([]string{}, fam.ipArgs...), "route", "del", "local", "default", "dev", "lo", "table", boxRouteTable)...)

		ipt := fam.iptBin
		add(ipt, "-w", "100", "-t", "mangle", "-D", "PREROUTING", "-j", "BOX_EXTERNAL")
		add(ipt, "-w", "100", "-t", "mangle", "-D", "PREROUTING", "-p", "tcp", "-m", "socket", "-j", "DIVERT")
		add(ipt, "-w", "100", "-t", "mangle", "-D", "OUTPUT", "-j", "BOX_LOCAL")

		for _, ch := range []string{"BOX_EXTERNAL", "BOX_LOCAL", fam.localChain, "DIVERT"} {
			add(ipt, "-w", "100", "-t", "mangle", "-F", ch)
			add(ipt, "-w", "100", "-t", "mangle", "-X", ch)
		}

		add(ipt, "-w", "100", "-D", "OUTPUT", "-p", "udp", "-m", "multiport", "--dport", "443,80", "-j", "REJECT")
		add(ipt, "-w", "100", "-D", "OUTPUT", "-d", fam.loopback, "-p", "tcp", "-m", "owner", "--uid-owner", boxOwnerUID, "--gid-owner", boxOwnerGID, "-m", "tcp", "--dport", tproxyPort, "-j", "REJECT")
		add(ipt, "-w", "100", "-D", "OUTPUT", "-d", fam.loopback, "-p", "tcp", "-m", "owner", "--uid-owner", boxOwnerUID, "--gid-owner", boxOwnerGID, "-m", "tcp", "--dport", redirPort, "-j", "REJECT")

		add(ipt, "-w", "100", "-D", "FORWARD", "-i", tunDev, "-j", "ACCEPT")
		add(ipt, "-w", "100", "-D", "FORWARD", "-o", tunDev, "-j", "ACCEPT")

		if !fam.isV6 {
			add(ipt, "-w", "100", "-t", "nat", "-D", "PREROUTING", "-j", "BOX_EXTERNAL")
			add(ipt, "-w", "100", "-t", "nat", "-D", "OUTPUT", "-j", "BOX_LOCAL")
			add(ipt, "-w", "100", "-t", "nat", "-D", "PREROUTING", "-j", "CLASH_DNS_EXTERNAL")
			add(ipt, "-w", "100", "-t", "nat", "-D", "OUTPUT", "-j", "CLASH_DNS_LOCAL")

			for _, ch := range []string{"BOX_EXTERNAL", "BOX_LOCAL", "LOCAL_IP_V4", "CLASH_DNS_EXTERNAL", "CLASH_DNS_LOCAL"} {
				add(ipt, "-w", "100", "-t", "nat", "-F", ch)
				add(ipt, "-w", "100", "-t", "nat", "-X", ch)
			}

			if fakeIPRange != "" {
				add(ipt, "-w", "100", "-t", "nat", "-D", "OUTPUT", "-d", fakeIPRange, "-p", "icmp", "-j", "DNAT", "--to-destination", "127.0.0.1")
				add(ipt, "-w", "100", "-t", "nat", "-D", "PREROUTING", "-d", fakeIPRange, "-p", "icmp", "-j", "DNAT", "--to-destination", "127.0.0.1")
			}
		}
	}

	return cmds
}

func isBestEffortFirewallCommand(c []string) bool {
	if len(c) == 0 {
		return true
	}
	if c[0] == "sysctl" {
		return true
	}
	for _, arg := range c {
		if arg == "-N" || arg == "del" || arg == "unreachable" {
			return true
		}
	}
	return false
}
