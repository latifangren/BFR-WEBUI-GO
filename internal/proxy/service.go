package proxy

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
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
	cmdParts = append(cmdParts, env...)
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
