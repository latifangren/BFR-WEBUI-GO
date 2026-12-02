package proxy

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"bfr-webui-go/internal/logger"
)

type SubsConfig struct {
	SubscriptionURLs []string `json:"subscription_urls"`
	AutoUpdate       bool     `json:"auto_update"`
	IntervalCron     string   `json:"interval_cron"`
	LastUpdated      string   `json:"last_updated"`
}

func GetSubsConfig() SubsConfig {
	cfg := SubsConfig{SubscriptionURLs: make([]string, 0), IntervalCron: "0 0,6,12,18 * * *"}
	settings, _ := LoadBoxSettings()
	cfg.AutoUpdate = settings.RunCrontab && settings.UpdateSubscription
	if settings.UpdateInterval != "" {
		cfg.IntervalCron = settings.UpdateInterval
	}
	data, err := os.ReadFile(GetSettingsPath())
	if err == nil {
		for _, line := range strings.Split(string(data), "\n") {
			line = strings.TrimSpace(line)
			if strings.HasPrefix(line, "subscription_url_clash=") {
				for _, u := range parseSettingsStringList(strings.TrimPrefix(line, "subscription_url_clash=")) {
					if validateSubscriptionURL(u) == nil {
						cfg.SubscriptionURLs = append(cfg.SubscriptionURLs, u)
					}
				}
			}
		}
	}
	return cfg
}

const maxSubscriptionBytes = 10 << 20

func validateSubscriptionURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("invalid URL: %w", err)
	}
	if !strings.EqualFold(u.Scheme, "https") {
		return fmt.Errorf("only HTTPS subscription URLs are allowed")
	}
	if u.User != nil {
		return fmt.Errorf("subscription URL must not include credentials")
	}
	host := strings.ToLower(strings.TrimSuffix(u.Hostname(), "."))
	if host == "localhost" || strings.HasSuffix(host, ".localhost") || strings.HasSuffix(host, ".local") {
		return fmt.Errorf("local subscription hosts are not allowed")
	}
	if ip := net.ParseIP(host); ip != nil && (!ip.IsGlobalUnicast() || ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast()) {
		return fmt.Errorf("non-public subscription address is not allowed")
	}
	ips, err := net.LookupIP(host)
	if err == nil {
		for _, ip := range ips {
			if !ip.IsGlobalUnicast() || ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast() {
				return fmt.Errorf("subscription host resolves to a non-public address")
			}
		}
	}
	return nil
}

func UpdateSubscriptionNow(targetURL string) (string, error) {
	if targetURL == "" {
		cfg := GetSubsConfig()
		if len(cfg.SubscriptionURLs) > 0 {
			targetURL = cfg.SubscriptionURLs[0]
		}
	}
	if targetURL == "" {
		return "", fmt.Errorf("no subscription URL configured")
	}
	if err := validateSubscriptionURL(targetURL); err != nil {
		return "", err
	}
	req, err := http.NewRequest(http.MethodGet, targetURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "BFR-WebUI-Go")
	client := &http.Client{Timeout: 45 * time.Second, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) >= 5 {
			return fmt.Errorf("too many redirects")
		}
		return validateSubscriptionURL(req.URL.String())
	}}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("download failed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("HTTP %d: %s", resp.StatusCode, resp.Status)
	}
	if resp.ContentLength > maxSubscriptionBytes {
		return "", fmt.Errorf("download too large (maximum 10 MiB)")
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxSubscriptionBytes+1))
	if err != nil {
		return "", err
	}
	if len(body) < 100 || len(body) > maxSubscriptionBytes {
		return "", fmt.Errorf("subscription has invalid size (%d bytes)", len(body))
	}
	dest := DetectConfigPath()
	if dest == "" {
		dest = filepath.Join(GetBoxBasePath(), "clash", "config.yaml")
	}
	if err := atomicReplaceWithBackup(dest, body, 0644); err != nil {
		return "", err
	}
	logger.Get().Infof("proxy", "Updated subscription config (%d bytes)", len(body))
	if LoadRuntimeState().Running {
		go func() { _ = ControlService("restart") }()
	}
	return fmt.Sprintf("Updated subscription config (%d bytes).", len(body)), nil
}

func UpdateGeoXNow() (string, error) {
	settings, _ := LoadBoxSettings()
	spec, ok := LookupCoreSpec(settings.BinName, settings.XClashOption)
	if !ok {
		return "", fmt.Errorf("unknown core %q", settings.BinName)
	}
	baseDir := filepath.Join(GetBoxBasePath(), filepath.Dir(filepath.FromSlash(spec.DefaultConfigRelPath)))
	if err := os.MkdirAll(baseDir, 0755); err != nil {
		return "", err
	}
	type asset struct{ name, url string }
	var assets []asset
	switch spec.ID {
	case CoreMihomo, CoreClash:
		assets = []asset{{"GeoIP.dat", "https://github.com/MetaCubeX/meta-rules-dat/raw/release/geoip-lite.dat"}, {"GeoSite.dat", "https://github.com/MetaCubeX/meta-rules-dat/raw/release/geosite.dat"}}
	case CoreSingBox:
		assets = []asset{{"geoip.db", "https://github.com/MetaCubeX/meta-rules-dat/raw/release/geoip-lite.db"}, {"geosite.db", "https://github.com/MetaCubeX/meta-rules-dat/raw/release/geosite.db"}}
	default:
		assets = []asset{{"geoip.dat", "https://github.com/MetaCubeX/meta-rules-dat/raw/release/geoip-lite.dat"}, {"geosite.dat", "https://github.com/MetaCubeX/meta-rules-dat/raw/release/geosite.dat"}}
	}
	client := &http.Client{Timeout: 2 * time.Minute, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) >= 5 {
			return fmt.Errorf("too many redirects")
		}
		host := strings.ToLower(req.URL.Hostname())
		if req.URL.Scheme != "https" || (host != "github.com" && host != "raw.githubusercontent.com") {
			return fmt.Errorf("redirect to untrusted Geo host %q refused", host)
		}
		return nil
	}}
	for _, a := range assets {
		req, _ := http.NewRequest(http.MethodGet, a.url, nil)
		req.Header.Set("User-Agent", "BFR-WebUI-Go")
		resp, err := client.Do(req)
		if err != nil {
			return "", fmt.Errorf("download %s: %w", a.name, err)
		}
		if resp.StatusCode != http.StatusOK {
			resp.Body.Close()
			return "", fmt.Errorf("download %s returned HTTP %d", a.name, resp.StatusCode)
		}
		if resp.ContentLength > 128<<20 {
			resp.Body.Close()
			return "", fmt.Errorf("Geo asset %s exceeds 128 MiB", a.name)
		}
		body, err := io.ReadAll(io.LimitReader(resp.Body, (128<<20)+1))
		resp.Body.Close()
		if err != nil {
			return "", err
		}
		if len(body) < 1024 || len(body) > 128<<20 {
			return "", fmt.Errorf("Geo asset %s has invalid size (%d bytes)", a.name, len(body))
		}
		if err := atomicReplaceWithBackup(filepath.Join(baseDir, a.name), body, 0644); err != nil {
			return "", err
		}
	}
	return fmt.Sprintf("Updated Geo data for %s (%d files).", spec.Label, len(assets)), nil
}

func UpdateConfiguredGeoAndSubscription() []error {
	settings, _ := LoadBoxSettings()
	if !settings.RunCrontab {
		return nil
	}
	var errs []error
	if settings.UpdateGeo {
		if _, err := UpdateGeoXNow(); err != nil {
			errs = append(errs, fmt.Errorf("Geo update: %w", err))
		}
	}
	if settings.UpdateSubscription {
		if _, err := UpdateSubscriptionNow(""); err != nil {
			errs = append(errs, fmt.Errorf("subscription update: %w", err))
		}
	}
	return errs
}

func atomicReplaceWithBackup(path string, content []byte, mode os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".bfr-update-*")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)
	if _, err := tmp.Write(content); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Chmod(mode); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if _, err := os.Stat(path); err == nil {
		if err := copyFileContents(path, path+".bak", mode); err != nil {
			return err
		}
	}
	return os.Rename(tmpPath, path)
}
