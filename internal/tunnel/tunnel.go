package tunnel

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"syscall"
	"time"

	"bfr-webui-go/internal/config"
	"bfr-webui-go/internal/logger"
)

type TunnelConfig struct {
	Engine            string `json:"engine"` // "cloudflare", "tailscale", "zerotier"
	Enabled           bool   `json:"enabled"`
	CloudflareToken   string `json:"cloudflare_token"`
	CloudflareQuick   bool   `json:"cloudflare_quick"`
	TailscaleAuthKey  string `json:"tailscale_auth_key"`
	ZeroTierNetworkID string `json:"zerotier_network_id"`
	NgrokAuthToken    string `json:"ngrok_auth_token"`
	PinggyToken       string `json:"pinggy_token"`
}

type TunnelStatus struct {
	Engine      string   `json:"engine"`
	Active      bool     `json:"active"`
	PublicURL   string   `json:"public_url"`
	IPAddress   string   `json:"ip_address"`
	Logs        []string `json:"logs"`
	BinaryFound bool     `json:"binary_found"`
	BinaryPath  string   `json:"binary_path"`
}

type Manager struct {
	mu           sync.RWMutex
	dataPath     string
	config       TunnelConfig
	active       bool
	publicURL    string
	ipAddress    string
	logs         []string
	cmd          *exec.Cmd
	cmdCancel    context.CancelFunc
	cmdDone      chan struct{}
	gen          uint64
	activeEngine string
}

var (
	globalManager *Manager
	once          sync.Once

	reURL               = regexp.MustCompile(`https://[a-zA-Z0-9-]+\.trycloudflare\.com`)
	reNgrokURL          = regexp.MustCompile(`https://[a-zA-Z0-9-]+\.ngrok-free\.app`)
	rePinggyURL         = regexp.MustCompile(`https://[a-zA-Z0-9-]+\.pinggy\.link|https://[a-zA-Z0-9-]+\.a\.pinggy\.online`)
	reZeroTierNetworkID = regexp.MustCompile(`^[0-9a-fA-F]{16}$`)
	reTailscaleAuthKey  = regexp.MustCompile(`^[a-zA-Z0-9._-]+$`)
)

func validateZeroTierNetworkID(id string) error {
	if id == "" {
		return fmt.Errorf("zerotier_network_id is required")
	}
	if !reZeroTierNetworkID.MatchString(id) {
		return fmt.Errorf("invalid zerotier_network_id: must be 16 hexadecimal characters")
	}
	return nil
}

func validateTailscaleAuthKey(key string) error {
	if key == "" {
		return nil
	}
	if !reTailscaleAuthKey.MatchString(key) {
		return fmt.Errorf("invalid tailscale_auth_key: contains disallowed characters")
	}
	return nil
}

func shellSingleQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "'\"'\"'") + "'"
}

func getStoragePath() string {
	return config.GetPersistentFilePath("tunnel.json")
}

func newManager() *Manager {
	m := &Manager{
		dataPath: getStoragePath(),
		config: TunnelConfig{
			Engine:          "cloudflare",
			Enabled:         false,
			CloudflareQuick: true,
		},
		logs: make([]string, 0),
	}
	_, _ = m.LoadConfig()
	return m
}

func GetManager() *Manager {
	once.Do(func() {
		globalManager = newManager()
	})
	return globalManager
}

func (m *Manager) log(msg string) {
	entry := fmt.Sprintf("[%s] %s", time.Now().Format("15:04:05"), msg)
	m.logs = append(m.logs, entry)
	if len(m.logs) > 50 {
		m.logs = m.logs[len(m.logs)-50:]
	}
}

func (m *Manager) monitorOutput(gen uint64, readers []io.Reader, urlPattern *regexp.Regexp, label string) *sync.WaitGroup {
	var wg sync.WaitGroup
	for _, reader := range readers {
		wg.Add(1)
		go func(reader io.Reader) {
			defer wg.Done()
			scanner := bufio.NewScanner(reader)
			for scanner.Scan() {
				if urlPattern == nil {
					continue
				}
				if match := urlPattern.FindString(scanner.Text()); match != "" {
					m.mu.Lock()
					if m.gen == gen {
						m.publicURL = match
						m.log(fmt.Sprintf("%s Public URL: %s", label, match))
					}
					m.mu.Unlock()
				}
			}
			if err := scanner.Err(); err != nil {
				logger.Get().Warnf("Tunnel", "%s output scan failed: %v", label, err)
			}
		}(reader)
	}
	return &wg
}

// launchProcess starts cmd with stdout/stderr pipes, registers it as the active
// tunnel process under m.mu (caller must hold m.mu), drains output concurrently,
// and spawns a reaper goroutine that exclusively owns cmd.Wait().
func (m *Manager) launchProcess(cmd *exec.Cmd, cancel context.CancelFunc, urlPattern *regexp.Regexp, label string, startLog string) error {
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return fmt.Errorf("failed creating %s stdout pipe: %w", strings.ToLower(label), err)
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return fmt.Errorf("failed creating %s stderr pipe: %w", strings.ToLower(label), err)
	}

	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	} else {
		cmd.SysProcAttr.Setpgid = true
	}

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("failed starting %s: %w", strings.ToLower(label), err)
	}

	m.gen++
	gen := m.gen
	done := make(chan struct{})

	m.cmd = cmd
	m.cmdCancel = cancel
	m.cmdDone = done
	m.active = true
	m.log(startLog)

	// Drain stdout and stderr concurrently before cmd.Wait() closes the pipes.
	outputWG := m.monitorOutput(gen, []io.Reader{stdout, stderr}, urlPattern, label)
	go m.reapProcess(gen, cmd, cancel, outputWG, done, label)
	return nil
}

func (m *Manager) reapProcess(gen uint64, cmd *exec.Cmd, cancel context.CancelFunc, outputWG *sync.WaitGroup, done chan struct{}, label string) {
	defer close(done)
	outputWG.Wait()
	err := cmd.Wait()
	cancel()

	m.mu.Lock()
	defer m.mu.Unlock()

	if m.gen == gen && m.cmd == cmd {
		m.cmd = nil
		m.cmdCancel = nil
		m.cmdDone = nil
		m.active = false
		m.publicURL = ""
		m.ipAddress = ""
		m.activeEngine = ""
		if err != nil {
			m.log(fmt.Sprintf("%s exited: %v", label, err))
			logger.Get().Warnf("Tunnel", "%s exited: %v", label, err)
		} else {
			m.log(fmt.Sprintf("%s exited cleanly", label))
			logger.Get().Infof("Tunnel", "%s exited cleanly", label)
		}
	}
}

func (m *Manager) LoadConfig() (*TunnelConfig, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	buf, err := os.ReadFile(m.dataPath)
	if err != nil && m.dataPath != "tunnel.json" {
		buf, err = os.ReadFile("tunnel.json")
	}

	if err == nil {
		buf = bytes.TrimPrefix(buf, []byte("\xef\xbb\xbf"))
		var cfg TunnelConfig
		if err := json.Unmarshal(buf, &cfg); err == nil {
			if cfg.Engine == "" {
				cfg.Engine = "cloudflare"
			}
			m.config = cfg
			return &m.config, nil
		}
	}

	return &m.config, nil
}

func (m *Manager) SaveConfig(cfg *TunnelConfig) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if cfg == nil {
		return fmt.Errorf("config cannot be nil")
	}

	m.config = *cfg

	buf, err := json.MarshalIndent(m.config, "", "  ")
	if err != nil {
		return err
	}

	dir := filepath.Dir(m.dataPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		m.dataPath = "tunnel.json"
	}

	if err := config.WriteFileAtomic(m.dataPath, buf, 0644); err != nil {
		if m.dataPath != "tunnel.json" {
			_ = config.WriteFileAtomic("tunnel.json", buf, 0644)
		}
		return err
	}

	return nil
}

func GetBinDir() string {
	dir := filepath.Join(config.GetPersistentDataDir(), "bin")
	_ = os.MkdirAll(dir, 0755)
	return dir
}

// FindBinary searches for the tunnel binary in PATH or Magisk/KernelSU/APatch module directories.
func FindBinary(engine string) string {
	var names []string
	switch strings.ToLower(engine) {
	case "cloudflare":
		names = []string{"cloudflared"}
	case "tailscale":
		names = []string{"tailscale", "tailscaled"}
	case "zerotier":
		names = []string{"zerotier-one", "zerotier-cli"}
	case "ngrok":
		names = []string{"ngrok"}
	case "pinggy":
		names = []string{"ssh"}
	default:
		return ""
	}

	// 0. Search in persistent bin dir first
	binDir := GetBinDir()
	for _, name := range names {
		p := filepath.Join(binDir, name)
		if fi, err := os.Stat(p); err == nil && !fi.IsDir() {
			return p
		}
	}

	// 1. Search in PATH
	for _, name := range names {
		if path, err := exec.LookPath(name); err == nil {
			return path
		}
	}

	// 2. Search in standard Android / Magisk module binary locations
	searchDirs := []string{
		"/data/adb/modules/bfr_webui_go/bin",
		"/data/adb/modules/cloudflared/bin",
		"/data/adb/modules/tailscale/bin",
		"/data/adb/modules/zerotier/bin",
		"/data/adb/ap/bin",
		"/data/adb/ksu/bin",
		"/data/local/tmp",
		"/system/bin",
		"/system/xbin",
	}

	for _, dir := range searchDirs {
		for _, name := range names {
			p := filepath.Join(dir, name)
			if fi, err := os.Stat(p); err == nil && !fi.IsDir() {
				return p
			}
		}
	}

	return ""
}

// DownloadBinary streams and saves a tunnel binary file into GetBinDir().
func DownloadBinary(engine string, reader io.Reader, fileName string) (string, error) {
	if reader == nil {
		return "", fmt.Errorf("reader cannot be nil")
	}

	engineLower := strings.ToLower(engine)
	targetName := ""
	switch engineLower {
	case "cloudflare":
		targetName = "cloudflared"
	case "ngrok":
		targetName = "ngrok"
	case "tailscale":
		targetName = "tailscale"
	case "zerotier":
		targetName = "zerotier-one"
	default:
		targetName = filepath.Base(fileName)
	}

	targetPath := filepath.Join(GetBinDir(), targetName)
	outFile, err := os.OpenFile(targetPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0755)
	if err != nil {
		return "", fmt.Errorf("failed creating binary target path: %w", err)
	}
	defer outFile.Close()

	if _, err := io.Copy(outFile, reader); err != nil {
		_ = os.Remove(targetPath)
		return "", fmt.Errorf("failed saving binary file: %w", err)
	}

	// Grant executable permissions
	_ = os.Chmod(targetPath, 0755)
	logger.Get().Infof("Tunnel", "Binary %s installed successfully to %s", targetName, targetPath)
	return targetPath, nil
}

func (m *Manager) StopTunnel() error {
	m.mu.Lock()
	cmd := m.cmd
	cancel := m.cmdCancel
	done := m.cmdDone

	m.gen++
	m.cmd = nil
	m.cmdCancel = nil
	m.cmdDone = nil
	m.active = false
	m.publicURL = ""
	m.ipAddress = ""
	m.activeEngine = ""
	m.log("Tunnel service stopped")
	m.mu.Unlock()

	if cancel != nil {
		cancel()
	}

	if cmd != nil && cmd.Process != nil {
		// Kill the whole process group so grandchildren inheriting stdout/stderr
		// are terminated before the reaper waits on outputWG and cmd.Wait().
		if err := syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL); err != nil {
			_ = cmd.Process.Kill()
		}
	}

	if done != nil {
		select {
		case <-done:
		case <-time.After(2 * time.Second):
			logger.Get().Warnf("Tunnel", "Timed out waiting for tunnel process reaper")
		}
	}

	logger.Get().Infof("Tunnel", "Tunnel service stopped")
	return nil
}

func (m *Manager) StartTunnel(cfg TunnelConfig) error {
	if err := m.SaveConfig(&cfg); err != nil {
		return err
	}

	if !cfg.Enabled {
		return m.StopTunnel()
	}

	_ = m.StopTunnel()

	m.mu.Lock()
	muHeld := true
	unlock := func() {
		if muHeld {
			m.mu.Unlock()
			muHeld = false
		}
	}
	defer unlock()

	binPath := FindBinary(cfg.Engine)
	if binPath == "" {
		m.log(fmt.Sprintf("Error: Binary for engine %s not found", cfg.Engine))
		return fmt.Errorf("binary for engine %s not found", cfg.Engine)
	}

	ctx, cancel := context.WithCancel(context.Background())
	m.gen++
	startGen := m.gen
	m.cmdCancel = cancel
	m.activeEngine = cfg.Engine
	started := false
	defer func() {
		if !started {
			cancel()
			if !muHeld {
				m.mu.Lock()
				muHeld = true
			}
			if m.gen == startGen {
				m.cmdCancel = nil
				m.activeEngine = ""
			}
		}
	}()

	switch strings.ToLower(cfg.Engine) {
	case "cloudflare":
		var args []string
		if cfg.CloudflareToken != "" && !cfg.CloudflareQuick {
			args = []string{"tunnel", "run", "--token", cfg.CloudflareToken}
		} else {
			args = []string{"tunnel", "--url", "http://localhost:80"}
		}

		cmd := exec.CommandContext(ctx, binPath, args...)
		if err := m.launchProcess(cmd, cancel, reURL, "Cloudflare", fmt.Sprintf("Started Cloudflare Tunnel (%s)", binPath)); err != nil {
			return err
		}
		started = true

	case "tailscale":
		if err := validateTailscaleAuthKey(cfg.TailscaleAuthKey); err != nil {
			return err
		}

		cmdStr := fmt.Sprintf("%s up", shellSingleQuote(binPath))
		if cfg.TailscaleAuthKey != "" {
			cmdStr = fmt.Sprintf("%s up --authkey %s", shellSingleQuote(binPath), shellSingleQuote(cfg.TailscaleAuthKey))
		}
		ipCmdStr := fmt.Sprintf("%s ip -4", shellSingleQuote(binPath))

		// Release m.mu during synchronous su calls so GetStatus/StopTunnel never block.
		unlock()
		out, err := config.ExecSuTimeout(15*time.Second, cmdStr)
		if err != nil {
			return fmt.Errorf("failed starting Tailscale: %v, output: %s", err, string(out))
		}
		ipOut, ipErr := config.ExecSuTimeout(5*time.Second, ipCmdStr)

		m.mu.Lock()
		muHeld = true
		if m.gen != startGen {
			// StopTunnel ran while su commands were in flight; leave stopped state intact.
			started = true
			return nil
		}
		m.active = true
		started = true
		m.log("Tailscale connected successfully")
		if ipErr == nil {
			m.ipAddress = strings.TrimSpace(string(ipOut))
		}

	case "zerotier":
		if err := validateZeroTierNetworkID(cfg.ZeroTierNetworkID); err != nil {
			return err
		}

		joinCmdStr := fmt.Sprintf("%s join %s", shellSingleQuote(binPath), shellSingleQuote(cfg.ZeroTierNetworkID))
		listCmdStr := fmt.Sprintf("%s listnetworks", shellSingleQuote(binPath))

		unlock()
		out, err := config.ExecSuTimeout(15*time.Second, joinCmdStr)
		if err != nil {
			return fmt.Errorf("failed joining ZeroTier network: %v, output: %s", err, string(out))
		}
		listOut, listErr := config.ExecSuTimeout(5*time.Second, listCmdStr)

		m.mu.Lock()
		muHeld = true
		if m.gen != startGen {
			started = true
			return nil
		}
		m.active = true
		started = true
		m.log(fmt.Sprintf("ZeroTier joined network %s", cfg.ZeroTierNetworkID))
		if listErr == nil {
			fields := strings.Fields(string(listOut))
			for _, f := range fields {
				if ip := net.ParseIP(strings.Split(f, "/")[0]); ip != nil {
					m.ipAddress = ip.String()
					break
				}
			}
		}

	case "ngrok":
		if cfg.NgrokAuthToken != "" {
			unlock()
			_ = exec.CommandContext(ctx, binPath, "config", "add-authtoken", cfg.NgrokAuthToken).Run()
			m.mu.Lock()
			muHeld = true
			if m.gen != startGen {
				started = true
				return nil
			}
		}
		cmd := exec.CommandContext(ctx, binPath, "http", "80", "--log=stdout")
		if err := m.launchProcess(cmd, cancel, reNgrokURL, "Ngrok", fmt.Sprintf("Started Ngrok Tunnel (%s)", binPath)); err != nil {
			return err
		}
		started = true

	case "pinggy":
		userHost := "a.pinggy.io"
		if cfg.PinggyToken != "" {
			userHost = cfg.PinggyToken + "@a.pinggy.io"
		}
		cmd := exec.CommandContext(ctx, binPath, "-p", "443", "-R", "0:localhost:80", "-o", "StrictHostKeyChecking=no", "-o", "ServerAliveInterval=30", userHost)
		if err := m.launchProcess(cmd, cancel, rePinggyURL, "Pinggy", fmt.Sprintf("Started Pinggy SSH Tunnel (%s)", binPath)); err != nil {
			return err
		}
		started = true
	}

	logger.Get().Infof("Tunnel", "Tunnel started successfully using engine %s", cfg.Engine)
	return nil
}

func (m *Manager) GetStatus() TunnelStatus {
	m.mu.RLock()
	defer m.mu.RUnlock()

	engine := m.config.Engine
	if engine == "" {
		engine = "cloudflare"
	}

	binPath := FindBinary(engine)

	logsCopy := make([]string, len(m.logs))
	copy(logsCopy, m.logs)

	return TunnelStatus{
		Engine:      engine,
		Active:      m.active,
		PublicURL:   m.publicURL,
		IPAddress:   m.ipAddress,
		Logs:        logsCopy,
		BinaryFound: binPath != "",
		BinaryPath:  binPath,
	}
}
