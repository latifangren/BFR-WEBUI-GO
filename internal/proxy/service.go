package proxy

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"bfr-webui-go/internal/config"
	"bfr-webui-go/internal/logger"
)

// CommandRunner abstracts privileged command execution for testability.
type CommandRunner func(name string, args ...string) ([]byte, error)

var runPrivilegedCmd CommandRunner = defaultPrivilegedRunner

func defaultPrivilegedRunner(name string, args ...string) ([]byte, error) {
	if config.SUBin != "" && os.Geteuid() != 0 {
		var quoted []string
		quoted = append(quoted, shellQuote(name))
		for _, a := range args {
			quoted = append(quoted, shellQuote(a))
		}
		return exec.Command(config.SUBin, "-c", strings.Join(quoted, " ")).CombinedOutput()
	}
	return exec.Command(name, args...).CombinedOutput()
}

// SetCommandRunnerForTest overrides the command runner in unit tests.
func SetCommandRunnerForTest(fn CommandRunner) func() {
	prev := runPrivilegedCmd
	runPrivilegedCmd = fn
	return func() {
		runPrivilegedCmd = prev
	}
}

func shellQuote(s string) string {
	if s == "" {
		return "''"
	}
	if !strings.ContainsAny(s, " \t\n\"'\\$`!&|;<>()*?[]{}~") {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// ServiceRuntimeState reports the current state of the native Go proxy service & firewall manager.
type ServiceRuntimeState struct {
	Driver          string `json:"driver"` // "native_go" or "legacy_box_scripts"
	Running         bool   `json:"running"`
	ActiveCore      string `json:"active_core"`
	BinaryPath      string `json:"binary_path"`
	ConfigPath      string `json:"config_path"`
	PID             int    `json:"pid"`
	NetworkMode     string `json:"network_mode"`
	FirewallEnabled bool   `json:"firewall_enabled"`
	TUNDevice       string `json:"tun_device,omitempty"`
	LastStartedAt   string `json:"last_started_at,omitempty"`
	LastError       string `json:"last_error,omitempty"`
}

func getRuntimeStateFilePath() string {
	return filepath.Join(GetBoxBasePath(), "run", "bfr_runtime_state.json")
}

// LoadRuntimeState loads the persisted runtime state and reconciles it with live process checks.
func LoadRuntimeState() ServiceRuntimeState {
	settings, _ := LoadBoxSettings()
	spec, ok := LookupCoreSpec(settings.BinName, settings.XClashOption)
	if !ok {
		spec, _ = LookupCoreSpec("mihomo", "mihomo")
	}

	_, binPath, _ := ResolveCoreBinaryPath(spec)
	cfgPath, _ := ResolveCoreConfigPath(spec)

	driver := "native_go"
	if useLegacyBoxScripts() {
		driver = "legacy_box_scripts"
	}

	st := ServiceRuntimeState{
		Driver:      driver,
		ActiveCore:  string(spec.ID),
		BinaryPath:  binPath,
		ConfigPath:  cfgPath,
		NetworkMode: settings.NetworkMode,
	}

	if data, err := os.ReadFile(getRuntimeStateFilePath()); err == nil {
		_ = json.Unmarshal(data, &st)
		st.Driver = driver
		st.ActiveCore = string(spec.ID)
		st.BinaryPath = binPath
		st.ConfigPath = cfgPath
		st.NetworkMode = settings.NetworkMode
	}

	for _, proc := range spec.ProcessNames {
		if pid, running := checkRunning(proc); running && pid > 0 {
			st.Running = true
			st.PID = pid
			break
		}
	}
	if !st.Running {
		st.PID = 0
	}

	return st
}

func saveRuntimeState(st ServiceRuntimeState) {
	path := getRuntimeStateFilePath()
	_ = os.MkdirAll(filepath.Dir(path), 0755)
	if data, err := json.MarshalIndent(st, "", "  "); err == nil {
		_ = os.WriteFile(path, data, 0644)
	}
}

func useLegacyBoxScripts() bool {
	if strings.EqualFold(os.Getenv("BFR_PROXY_DRIVER"), "legacy") {
		boxService := filepath.Join(GetBoxBasePath(), "scripts", "box.service")
		if _, err := os.Stat(boxService); err == nil {
			return true
		}
	}
	return false
}

// PrepareCoreConfig synchronizes ports, TUN package filters, and mode-specific fields
// in the active core's configuration file, replacing box.service:prepare_clash / prepare_singbox / port sync.
func PrepareCoreConfig(spec CoreSpec, settings BoxSettings, appCfg AppProxyConfig) (string, error) {
	cfgPath, exists := ResolveCoreConfigPath(spec)
	if !exists {
		if err := ensureDefaultCoreConfig(spec, cfgPath, settings); err != nil {
			return cfgPath, err
		}
	}

	raw, err := os.ReadFile(cfgPath)
	if err != nil {
		return cfgPath, fmt.Errorf("failed to read %s config at %s: %w", spec.Label, cfgPath, err)
	}

	tproxyPort := parsePortOrDefault(settings.TproxyPort, 9898)
	redirPort := parsePortOrDefault(settings.RedirPort, 9797)
	mode := NetworkMode(strings.ToLower(strings.TrimSpace(settings.NetworkMode)))

	var updated []byte
	switch spec.ID {
	case CoreMihomo, CoreClash:
		updated = prepareClashYAMLConfig(raw, mode, tproxyPort, redirPort, appCfg)
	case CoreSingBox:
		updated, err = prepareSingBoxJSONConfig(raw, mode, tproxyPort, redirPort, appCfg)
		if err != nil {
			return cfgPath, err
		}
	case CoreXray, CoreV2fly:
		updated = prepareXrayV2flyConfig(raw, tproxyPort)
	case CoreHysteria:
		updated = prepareHysteriaYAMLConfig(raw, tproxyPort, redirPort)
	default:
		updated = raw
	}

	if !bytes.Equal(raw, updated) {
		if err := os.WriteFile(cfgPath, updated, 0644); err != nil {
			return cfgPath, fmt.Errorf("failed to write updated config %s: %w", cfgPath, err)
		}
	}
	return cfgPath, nil
}

func ensureDefaultCoreConfig(spec CoreSpec, cfgPath string, settings BoxSettings) error {
	if err := os.MkdirAll(filepath.Dir(cfgPath), 0755); err != nil {
		return err
	}
	tproxyPort := parsePortOrDefault(settings.TproxyPort, 9898)
	redirPort := parsePortOrDefault(settings.RedirPort, 9797)

	var content string
	switch spec.ID {
	case CoreMihomo, CoreClash:
		content = fmt.Sprintf(`mixed-port: 7890
redir-port: %d
tproxy-port: %d
allow-lan: true
mode: rule
log-level: info
external-controller: 127.0.0.1:9090
dns:
  enable: true
  ipv6: %t
  listen: 0.0.0.0:1053
  enhanced-mode: fake-ip
  fake-ip-range: 198.18.0.1/16
  nameserver:
    - 1.1.1.1
    - 8.8.8.8
tun:
  enable: false
  device: meta
  stack: gvisor
  dns-hijack:
    - any:53
  auto-route: true
  auto-detect-interface: true
proxies: []
proxy-groups:
  - name: PROXY
    type: select
    proxies:
      - DIRECT
rules:
  - MATCH,PROXY
`, redirPort, tproxyPort, settings.IPv6)

	case CoreSingBox:
		content = fmt.Sprintf(`{
  "log": {
    "level": "info"
  },
  "inbounds": [
    {
      "type": "tproxy",
      "tag": "tproxy-in",
      "listen": "::",
      "listen_port": %d
    },
    {
      "type": "redirect",
      "tag": "redirect-in",
      "listen": "::",
      "listen_port": %d
    }
  ],
  "outbounds": [
    {
      "type": "direct",
      "tag": "direct"
    }
  ]
}
`, tproxyPort, redirPort)

	case CoreXray, CoreV2fly:
		content = fmt.Sprintf(`{
  "log": {
    "loglevel": "warning"
  },
  "inbounds": [
    {
      "tag": "tproxy-in",
      "port": %d,
      "protocol": "dokodemo-door",
      "settings": {
        "network": "tcp,udp",
        "followRedirect": true
      },
      "streamSettings": {
        "sockopt": {
          "tproxy": "tproxy"
        }
      }
    }
  ],
  "outbounds": [
    {
      "protocol": "freedom",
      "tag": "direct"
    }
  ]
}
`, tproxyPort)

	case CoreHysteria:
		content = fmt.Sprintf(`server: example.com:443
auth: password
tcpRedirect:
  listen: :%d
tcpTProxy:
  listen: :%d
udpTProxy:
  listen: :%d
`, redirPort, tproxyPort, tproxyPort)
	}

	return os.WriteFile(cfgPath, []byte(content), 0644)
}

var (
	reClashTproxyPort = regexp.MustCompile(`(?m)^(\s*tproxy-port:\s*)[0-9]+`)
	reClashRedirPort  = regexp.MustCompile(`(?m)^(\s*redir-port:\s*)[0-9]+`)
	reHysteriaTCPRed  = regexp.MustCompile(`(?ms)(tcpRedirect:\s*\n\s*listen:\s*):[0-9]+`)
	reHysteriaTCPTP   = regexp.MustCompile(`(?ms)(tcpTProxy:\s*\n\s*listen:\s*):[0-9]+`)
	reHysteriaUDPTP   = regexp.MustCompile(`(?ms)(udpTProxy:\s*\n\s*listen:\s*):[0-9]+`)
)

func prepareClashYAMLConfig(raw []byte, mode NetworkMode, tproxyPort, redirPort int, appCfg AppProxyConfig) []byte {
	text := string(raw)

	if reClashTproxyPort.MatchString(text) {
		text = reClashTproxyPort.ReplaceAllString(text, fmt.Sprintf("${1}%d", tproxyPort))
	} else {
		text = fmt.Sprintf("tproxy-port: %d\n%s", tproxyPort, text)
	}

	if reClashRedirPort.MatchString(text) {
		text = reClashRedirPort.ReplaceAllString(text, fmt.Sprintf("${1}%d", redirPort))
	} else {
		text = fmt.Sprintf("redir-port: %d\n%s", redirPort, text)
	}

	wantTUN := mode == ModeTUN || mode == ModeMixed
	if wantTUN && !strings.Contains(text, "\ntun:") && !strings.HasPrefix(text, "tun:") {
		text += "\ntun:\n  enable: true\n  device: meta\n  stack: gvisor\n  auto-route: true\n  auto-detect-interface: true\n"
	}

	lines := strings.Split(text, "\n")
	inTUN := false
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if !strings.HasPrefix(line, " ") && !strings.HasPrefix(line, "\t") && strings.HasSuffix(trimmed, ":") {
			inTUN = trimmed == "tun:"
			continue
		}
		if inTUN && strings.HasPrefix(trimmed, "enable:") {
			indent := line[:len(line)-len(strings.TrimLeft(line, " \t"))]
			lines[i] = fmt.Sprintf("%senable: %t", indent, wantTUN)
		}
	}
	text = strings.Join(lines, "\n")

	// Per box.service:392: when package filter is configured in non-TUN mode with fake-ip, switch to redir-host.
	if mode != ModeTUN && len(appCfg.Packages) > 0 && strings.Contains(text, "enhanced-mode: fake-ip") {
		text = strings.Replace(text, "enhanced-mode: fake-ip", "enhanced-mode: redir-host", 1)
	}

	return []byte(text)
}

func prepareSingBoxJSONConfig(raw []byte, mode NetworkMode, tproxyPort, redirPort int, appCfg AppProxyConfig) ([]byte, error) {
	var doc map[string]interface{}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("invalid sing-box JSON config: %w", err)
	}

	var inbounds []interface{}
	if existing, ok := doc["inbounds"].([]interface{}); ok {
		inbounds = existing
	}

	wantTUN := mode == ModeTUN || mode == ModeMixed
	wantTProxy := mode == ModeTProxy || mode == ModeEnhance
	wantRedirect := mode == ModeRedirect || mode == ModeMixed || mode == ModeEnhance

	hasTUN := false
	hasTProxy := false
	hasRedirect := false

	filtered := make([]interface{}, 0, len(inbounds))
	for _, item := range inbounds {
		ib, ok := item.(map[string]interface{})
		if !ok {
			filtered = append(filtered, item)
			continue
		}
		typ, _ := ib["type"].(string)
		switch typ {
		case "tun":
			if !wantTUN {
				continue
			}
			hasTUN = true
			if _, ok := ib["interface_name"]; !ok {
				ib["interface_name"] = "tun0"
			}
			applySingBoxTUNPackages(ib, appCfg)
		case "tproxy":
			hasTProxy = true
			ib["listen_port"] = tproxyPort
		case "redirect":
			hasRedirect = true
			ib["listen_port"] = redirPort
		}
		filtered = append(filtered, ib)
	}

	if wantTUN && !hasTUN {
		tunInbound := map[string]interface{}{
			"type":                     "tun",
			"tag":                      "tun-in",
			"interface_name":           "tun0",
			"address":                  []string{"172.19.0.1/30"},
			"mtu":                      9000,
			"auto_route":               true,
			"strict_route":             true,
			"stack":                    "system",
			"endpoint_independent_nat": true,
		}
		applySingBoxTUNPackages(tunInbound, appCfg)
		filtered = append(filtered, tunInbound)
	}
	if wantTProxy && !hasTProxy {
		filtered = append(filtered, map[string]interface{}{
			"type":        "tproxy",
			"tag":         "tproxy-in",
			"listen":      "::",
			"listen_port": tproxyPort,
		})
	}
	if wantRedirect && !hasRedirect {
		filtered = append(filtered, map[string]interface{}{
			"type":        "redirect",
			"tag":         "redirect-in",
			"listen":      "::",
			"listen_port": redirPort,
		})
	}

	doc["inbounds"] = filtered
	return json.MarshalIndent(doc, "", "  ")
}

func applySingBoxTUNPackages(tunInbound map[string]interface{}, appCfg AppProxyConfig) {
	delete(tunInbound, "include_package")
	delete(tunInbound, "exclude_package")
	var pkgs []string
	for _, rawPkg := range appCfg.Packages {
		pkg := strings.TrimSpace(rawPkg)
		if idx := strings.IndexByte(pkg, ':'); idx >= 0 {
			pkg = pkg[idx+1:]
		}
		if pkg != "" {
			pkgs = append(pkgs, pkg)
		}
	}
	if len(pkgs) == 0 {
		return
	}
	if strings.EqualFold(appCfg.Mode, "whitelist") || strings.EqualFold(appCfg.Mode, "white") {
		tunInbound["include_package"] = pkgs
	} else {
		tunInbound["exclude_package"] = pkgs
	}
}

func prepareXrayV2flyConfig(raw []byte, tproxyPort int) []byte {
	var doc map[string]interface{}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return raw
	}
	if inbounds, ok := doc["inbounds"].([]interface{}); ok {
		for _, item := range inbounds {
			ib, ok := item.(map[string]interface{})
			if !ok {
				continue
			}
			proto, _ := ib["protocol"].(string)
			tag, _ := ib["tag"].(string)
			if proto == "dokodemo-door" && (tag == "" || tag == "tproxy-in") {
				ib["port"] = tproxyPort
			}
		}
	}
	out, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return raw
	}
	return out
}

func prepareHysteriaYAMLConfig(raw []byte, tproxyPort, redirPort int) []byte {
	text := string(raw)
	text = reHysteriaTCPRed.ReplaceAllString(text, fmt.Sprintf("${1}:%d", redirPort))
	text = reHysteriaTCPTP.ReplaceAllString(text, fmt.Sprintf("${1}:%d", tproxyPort))
	text = reHysteriaUDPTP.ReplaceAllString(text, fmt.Sprintf("${1}:%d", tproxyPort))
	return []byte(text)
}

func parsePortOrDefault(val string, fallback int) int {
	p, err := strconv.Atoi(strings.TrimSpace(val))
	if err != nil || p <= 0 || p > 65535 {
		return fallback
	}
	return p
}

// ValidateCoreConfigCommand builds the command line used by box.service to test a core configuration before launch.
func ValidateCoreConfigCommand(spec CoreSpec, binPath, cfgPath string) (args []string, env []string, supported bool) {
	boxDir := GetBoxBasePath()
	coreDir := filepath.Dir(cfgPath)

	switch spec.ID {
	case CoreMihomo, CoreClash:
		return []string{binPath, "-t", "-d", coreDir, "-f", cfgPath}, nil, true
	case CoreSingBox:
		return []string{binPath, "check", "-D", coreDir, "-c", cfgPath}, nil, true
	case CoreXray:
		return []string{binPath, "-test", "-confdir", filepath.Join(boxDir, "xray")},
			[]string{"XRAY_LOCATION_ASSET=" + filepath.Join(boxDir, "xray")}, true
	case CoreV2fly:
		return []string{binPath, "test", "-d", filepath.Join(boxDir, "v2fly")},
			[]string{"V2RAY_LOCATION_ASSET=" + filepath.Join(boxDir, "v2fly")}, true
	default:
		return nil, nil, false
	}
}

// BuildCoreRunCommand builds the command line used by box.service to start the selected core.
func BuildCoreRunCommand(spec CoreSpec, binPath, cfgPath string) (args []string, env []string) {
	boxDir := GetBoxBasePath()
	coreDir := filepath.Dir(cfgPath)

	switch spec.ID {
	case CoreMihomo, CoreClash:
		return []string{binPath, "-d", coreDir, "-f", cfgPath}, nil
	case CoreSingBox:
		return []string{binPath, "run", "-D", coreDir, "-c", cfgPath}, nil
	case CoreXray:
		return []string{binPath, "run", "-confdir", filepath.Join(boxDir, "xray")},
			[]string{"XRAY_LOCATION_ASSET=" + filepath.Join(boxDir, "xray")}
	case CoreV2fly:
		return []string{binPath, "run", "-d", filepath.Join(boxDir, "v2fly")},
			[]string{"V2RAY_LOCATION_ASSET=" + filepath.Join(boxDir, "v2fly")}
	case CoreHysteria:
		return []string{binPath, "-c", cfgPath}, nil
	default:
		return []string{binPath, "-d", coreDir, "-f", cfgPath}, nil
	}
}

// StartNativeService starts the configured Box core and applies transparent proxy firewall rules in Go.
func StartNativeService() error {
	settings, _ := LoadBoxSettings()
	spec, ok := LookupCoreSpec(settings.BinName, settings.XClashOption)
	if !ok {
		return fmt.Errorf("unknown proxy core %q", settings.BinName)
	}

	if _, _, err := ValidateCoreNetworkMode(settings.BinName, settings.XClashOption, settings.NetworkMode); err != nil {
		return err
	}

	_, binPath, installed := ResolveCoreBinaryPath(spec)
	if !installed {
		return fmt.Errorf("core %s is not installed at %s; install it from the Proxy Core Manager first", spec.Label, binPath)
	}
	_ = os.Chmod(binPath, 0755)

	// Maintain /data/adb/box/bin/clash symlink when Mihomo/Clash is active, matching box.service:xclash.
	if spec.ID == CoreMihomo || spec.ID == CoreClash {
		clashLink := filepath.Join(GetBoxBasePath(), "bin", "clash")
		if binPath != clashLink {
			_ = os.Remove(clashLink)
			_ = os.Symlink(binPath, clashLink)
		}
	}

	// Stop any already-running core before starting clean.
	for _, s := range GetCoreSpecs() {
		for _, proc := range s.ProcessNames {
			if pid, running := checkRunning(proc); running && pid > 0 {
				_ = StopNativeService()
				break
			}
		}
	}

	appCfg, _ := LoadAppProxyConfig()
	cfgPath, err := PrepareCoreConfig(spec, settings, appCfg)
	if err != nil {
		return err
	}

	runDir := filepath.Join(GetBoxBasePath(), "run")
	if err := os.MkdirAll(runDir, 0755); err != nil {
		return err
	}

	// Run core config pre-flight check (mihomo -t / sing-box check / xray -test / v2fly test).
	if testArgs, testEnv, hasCheck := ValidateCoreConfigCommand(spec, binPath, cfgPath); hasCheck {
		if out, err := runCoreCheck(testArgs, testEnv); err != nil {
			errMsg := strings.TrimSpace(string(out))
			if errMsg == "" {
				errMsg = err.Error()
			}
			return fmt.Errorf("%s configuration check failed: %s", spec.Label, errMsg)
		}
	}

	runArgs, runEnv := BuildCoreRunCommand(spec, binPath, cfgPath)
	logFile := filepath.Join(runDir, "runs.log")
	pidFile := filepath.Join(runDir, "box.pid")

	pid, err := launchCoreProcess(runArgs, runEnv, logFile, pidFile)
	if err != nil {
		return fmt.Errorf("failed to start %s: %w", spec.Label, err)
	}

	if settings.CgroupMemcg && settings.MemcgLimit != "" && pid > 0 {
		applyMemoryCgroupBestEffort(pid, settings.MemcgLimit)
	}

	// Apply transparent proxy firewall/routing rules; rollback process if firewall setup fails.
	if err := EnableTransparentFirewall(settings, spec); err != nil {
		logger.Get().Warnf("proxy", "Firewall setup encountered an error (%v); cleaning up rules", err)
		_ = DisableTransparentFirewall(settings)
		_ = stopAllCoreProcesses(pidFile)
		st := LoadRuntimeState()
		st.Running = false
		st.FirewallEnabled = false
		st.LastError = err.Error()
		saveRuntimeState(st)
		return fmt.Errorf("started %s but failed to apply %s firewall rules: %w", spec.Label, settings.NetworkMode, err)
	}

	st := ServiceRuntimeState{
		Driver:          "native_go",
		Running:         true,
		ActiveCore:      string(spec.ID),
		BinaryPath:      binPath,
		ConfigPath:      cfgPath,
		PID:             pid,
		NetworkMode:     settings.NetworkMode,
		FirewallEnabled: true,
		TUNDevice:       detectConfiguredTUNDevice(spec, cfgPath),
		LastStartedAt:   time.Now().UTC().Format(time.RFC3339),
	}
	saveRuntimeState(st)
	BroadcastLog(fmt.Sprintf("[BFR-Go] Started %s (PID %d) in %s mode", spec.Label, pid, settings.NetworkMode))
	return nil
}

// StopNativeService disables transparent proxy firewall rules and stops all Box core processes.
func StopNativeService() error {
	SetWatchdog(false)
	settings, _ := LoadBoxSettings()
	_ = DisableTransparentFirewall(settings)

	pidFile := filepath.Join(GetBoxBasePath(), "run", "box.pid")
	err := stopAllCoreProcesses(pidFile)

	st := LoadRuntimeState()
	st.Running = false
	st.PID = 0
	st.FirewallEnabled = false
	saveRuntimeState(st)
	BroadcastLog("[BFR-Go] Stopped proxy core and cleaned up transparent firewall rules")
	return err
}

func runCoreCheck(args []string, env []string) ([]byte, error) {
	if len(args) == 0 {
		return nil, nil
	}
	cmd := exec.Command(args[0], args[1:]...)
	if len(env) > 0 {
		cmd.Env = append(os.Environ(), env...)
	}
	return cmd.CombinedOutput()
}

func launchCoreProcess(args []string, env []string, logFile, pidFile string) (int, error) {
	var cmdParts []string
	for _, e := range env {
		cmdParts = append(cmdParts, e)
	}
	for _, a := range args {
		cmdParts = append(cmdParts, shellQuote(a))
	}
	cmdLine := fmt.Sprintf(
		"ulimit -SHn 1000000 2>/dev/null || true; nohup %s >> %s 2>&1 & echo $! > %s",
		strings.Join(cmdParts, " "),
		shellQuote(logFile),
		shellQuote(pidFile),
	)
	if out, err := runPrivilegedCmd("sh", "-c", cmdLine); err != nil {
		return 0, fmt.Errorf("%v (%s)", err, strings.TrimSpace(string(out)))
	}

	time.Sleep(250 * time.Millisecond)
	if data, err := os.ReadFile(pidFile); err == nil {
		if pid, err := strconv.Atoi(strings.TrimSpace(string(data))); err == nil && pid > 0 {
			return pid, nil
		}
	}
	return 0, nil
}

func stopAllCoreProcesses(pidFile string) error {
	if data, err := os.ReadFile(pidFile); err == nil {
		if pid := strings.TrimSpace(string(data)); pid != "" {
			_, _ = runPrivilegedCmd("kill", "-15", pid)
		}
		_ = os.Remove(pidFile)
	}

	for _, name := range []string{"mihomo", "clash", "sing-box", "xray", "v2fly", "v2ray", "hysteria"} {
		if pid, running := checkRunning(name); running && pid > 0 {
			_, _ = runPrivilegedCmd("kill", "-15", strconv.Itoa(pid))
		}
	}
	return nil
}

func applyMemoryCgroupBestEffort(pid int, limit string) {
	cgDir := "/sys/fs/cgroup/memory/box"
	cmd := fmt.Sprintf(
		"mkdir -p %s 2>/dev/null && echo %s > %s/memory.limit_in_bytes 2>/dev/null && echo %d > %s/cgroup.procs 2>/dev/null || true",
		shellQuote(cgDir),
		shellQuote(limit),
		shellQuote(cgDir),
		pid,
		shellQuote(cgDir),
	)
	_, _ = runPrivilegedCmd("sh", "-c", cmd)
}
