package proxy

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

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
