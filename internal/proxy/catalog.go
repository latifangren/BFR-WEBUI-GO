package proxy

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// CoreID identifies a proxy core supported by the Box for Root subsystem.
type CoreID string

const (
	CoreMihomo   CoreID = "mihomo"
	CoreSingBox  CoreID = "sing-box"
	CoreXray     CoreID = "xray"
	CoreV2fly    CoreID = "v2fly"
	CoreHysteria CoreID = "hysteria"
	CoreClash    CoreID = "clash" // Legacy/alias label; Box maps clash -> xclash/mihomo by default.
)

// NetworkMode identifies a transparent proxy routing mode supported by Box.
type NetworkMode string

const (
	ModeRedirect NetworkMode = "redirect"
	ModeTProxy   NetworkMode = "tproxy"
	ModeMixed    NetworkMode = "mixed"
	ModeEnhance  NetworkMode = "enhance"
	ModeTUN      NetworkMode = "tun"
)

// ModeSupportLevel describes whether a core supports a given network mode.
type ModeSupportLevel string

const (
	SupportUnsupported     ModeSupportLevel = "unsupported"
	SupportSupported       ModeSupportLevel = "supported"
	SupportConfigDependent ModeSupportLevel = "config_dependent"
)

// ArchiveFormat describes how an upstream release asset is packaged.
type ArchiveFormat string

const (
	ArchiveGzip  ArchiveFormat = "gzip"
	ArchiveTarGz ArchiveFormat = "tar.gz"
	ArchiveZip   ArchiveFormat = "zip"
	ArchiveRaw   ArchiveFormat = "raw"
)

// CoreSpec defines the static metadata, upstream release contract, and capability matrix for a Box core.
type CoreSpec struct {
	ID                   CoreID                           `json:"id"`
	BinName              string                           `json:"bin_name"`
	XClashOption         string                           `json:"xclash_option,omitempty"`
	Label                string                           `json:"label"`
	Description          string                           `json:"description"`
	Repo                 string                           `json:"repo"`
	License              string                           `json:"license"`
	ReleaseAPI           string                           `json:"release_api"`
	DownloadBase         string                           `json:"download_base"`
	ArchiveFormat        ArchiveFormat                    `json:"archive_format"`
	InstallRelPath       string                           `json:"install_rel_path"`
	FallbackRelPaths     []string                         `json:"fallback_rel_paths,omitempty"`
	DefaultConfigRelPath string                           `json:"default_config_rel_path"`
	ProcessNames         []string                         `json:"process_names"`
	Installable          bool                             `json:"installable"`
	InstallNotice        string                           `json:"install_notice,omitempty"`
	SupportsSubs         bool                             `json:"supports_subscriptions"`
	Modes                map[NetworkMode]ModeSupportLevel `json:"modes"`
	ModeNotes            map[NetworkMode]string           `json:"mode_notes,omitempty"`
}

// CoreCatalogItem combines static CoreSpec metadata with live on-device installation and process status.
type CoreCatalogItem struct {
	CoreSpec
	Installed        bool   `json:"installed"`
	InstalledPath    string `json:"installed_path"`
	InstalledVersion string `json:"installed_version,omitempty"`
	InstalledSource  string `json:"installed_source,omitempty"`
	InstalledAt      string `json:"installed_at,omitempty"`
	InstalledSHA256  string `json:"installed_sha256,omitempty"`
	SizeBytes        int64  `json:"size_bytes"`
	Running          bool   `json:"running"`
	PID              int    `json:"pid"`
	Memory           string `json:"memory,omitempty"`
	Active           bool   `json:"active"`
	ConfigPath       string `json:"config_path"`
	ConfigExists     bool   `json:"config_exists"`
	BackupExists     bool   `json:"backup_exists"`
	TargetABI        string `json:"target_abi"`
}

var allNetworkModes = []NetworkMode{
	ModeRedirect,
	ModeTProxy,
	ModeMixed,
	ModeEnhance,
	ModeTUN,
}

var coreSpecs = []CoreSpec{
	{
		ID:                   CoreMihomo,
		BinName:              "clash",
		XClashOption:         "mihomo",
		Label:                "Mihomo (Clash.Meta)",
		Description:          "Rule-based proxy core compatible with Clash/Mihomo configurations",
		Repo:                 "https://github.com/MetaCubeX/mihomo",
		License:              "GPL-3.0",
		ReleaseAPI:           "https://api.github.com/repos/MetaCubeX/mihomo/releases/latest",
		DownloadBase:         "https://github.com/MetaCubeX/mihomo/releases/download",
		ArchiveFormat:        ArchiveGzip,
		InstallRelPath:       "bin/xclash/mihomo",
		FallbackRelPaths:     []string{"bin/mihomo", "bin/clash"},
		DefaultConfigRelPath: "clash/config.yaml",
		ProcessNames:         []string{"mihomo", "clash"},
		Installable:          true,
		SupportsSubs:         true,
		Modes: map[NetworkMode]ModeSupportLevel{
			ModeRedirect: SupportConfigDependent,
			ModeTProxy:   SupportConfigDependent,
			ModeMixed:    SupportConfigDependent,
			ModeEnhance:  SupportConfigDependent,
			ModeTUN:      SupportConfigDependent,
		},
		ModeNotes: map[NetworkMode]string{
			ModeRedirect: "Requires redir-port listener in clash/config.yaml",
			ModeTProxy:   "Requires tproxy-port listener in clash/config.yaml",
			ModeMixed:    "Requires redir-port (TCP) and tun.enable (UDP) in clash/config.yaml",
			ModeEnhance:  "Requires redir-port (TCP) and tproxy-port (UDP) in clash/config.yaml",
			ModeTUN:      "Requires tun.enable and auto-route in clash/config.yaml",
		},
	},
	{
		ID:                   CoreSingBox,
		BinName:              "sing-box",
		Label:                "sing-box",
		Description:          "Universal proxy platform with TUN, TPROXY, and Redirect inbounds",
		Repo:                 "https://github.com/SagerNet/sing-box",
		License:              "GPL-3.0-or-later",
		ReleaseAPI:           "https://api.github.com/repos/SagerNet/sing-box/releases/latest",
		DownloadBase:         "https://github.com/SagerNet/sing-box/releases/download",
		ArchiveFormat:        ArchiveTarGz,
		InstallRelPath:       "bin/sing-box",
		DefaultConfigRelPath: "sing-box/config.json",
		ProcessNames:         []string{"sing-box"},
		Installable:          true,
		SupportsSubs:         true,
		Modes: map[NetworkMode]ModeSupportLevel{
			ModeRedirect: SupportConfigDependent,
			ModeTProxy:   SupportConfigDependent,
			ModeMixed:    SupportConfigDependent,
			ModeEnhance:  SupportConfigDependent,
			ModeTUN:      SupportConfigDependent,
		},
		ModeNotes: map[NetworkMode]string{
			ModeRedirect: "Requires redirect inbound in sing-box/config.json",
			ModeTProxy:   "Requires tproxy inbound in sing-box/config.json",
			ModeMixed:    "Requires redirect inbound (TCP) and tun inbound (UDP) in sing-box/config.json",
			ModeEnhance:  "Requires redirect inbound (TCP) and tproxy inbound (UDP) in sing-box/config.json",
			ModeTUN:      "Requires tun inbound in sing-box/config.json",
		},
	},
	{
		ID:                   CoreXray,
		BinName:              "xray",
		Label:                "Xray-core",
		Description:          "Xray transparent proxy engine (requires TPROXY network mode)",
		Repo:                 "https://github.com/XTLS/Xray-core",
		License:              "MPL-2.0",
		ReleaseAPI:           "https://api.github.com/repos/XTLS/Xray-core/releases/latest",
		DownloadBase:         "https://github.com/XTLS/Xray-core/releases/download",
		ArchiveFormat:        ArchiveZip,
		InstallRelPath:       "bin/xray",
		DefaultConfigRelPath: "xray/config.json",
		ProcessNames:         []string{"xray"},
		Installable:          true,
		SupportsSubs:         false,
		Modes: map[NetworkMode]ModeSupportLevel{
			ModeRedirect: SupportUnsupported,
			ModeTProxy:   SupportSupported,
			ModeMixed:    SupportUnsupported,
			ModeEnhance:  SupportUnsupported,
			ModeTUN:      SupportUnsupported,
		},
		ModeNotes: map[NetworkMode]string{
			ModeTProxy: "Requires dokodemo-door tproxy inbound on tproxy_port",
		},
	},
	{
		ID:                   CoreV2fly,
		BinName:              "v2fly",
		Label:                "v2fly (v2ray-core)",
		Description:          "V2Fly transparent proxy engine (requires TPROXY network mode)",
		Repo:                 "https://github.com/v2fly/v2ray-core",
		License:              "MIT",
		ReleaseAPI:           "https://api.github.com/repos/v2fly/v2ray-core/releases/latest",
		DownloadBase:         "https://github.com/v2fly/v2ray-core/releases/download",
		ArchiveFormat:        ArchiveZip,
		InstallRelPath:       "bin/v2fly",
		FallbackRelPaths:     []string{"bin/v2ray"},
		DefaultConfigRelPath: "v2fly/config.json",
		ProcessNames:         []string{"v2fly", "v2ray"},
		Installable:          true,
		SupportsSubs:         false,
		Modes: map[NetworkMode]ModeSupportLevel{
			ModeRedirect: SupportUnsupported,
			ModeTProxy:   SupportSupported,
			ModeMixed:    SupportUnsupported,
			ModeEnhance:  SupportUnsupported,
			ModeTUN:      SupportUnsupported,
		},
		ModeNotes: map[NetworkMode]string{
			ModeTProxy: "Requires dokodemo-door tproxy inbound on tproxy_port",
		},
	},
	{
		ID:                   CoreHysteria,
		BinName:              "hysteria",
		Label:                "Hysteria 2",
		Description:          "QUIC-based proxy engine supporting redirect, TPROXY, and enhance modes",
		Repo:                 "https://github.com/apernet/hysteria",
		License:              "MIT",
		ReleaseAPI:           "https://api.github.com/repos/apernet/hysteria/releases/latest",
		DownloadBase:         "https://github.com/apernet/hysteria/releases/download",
		ArchiveFormat:        ArchiveRaw,
		InstallRelPath:       "bin/hysteria",
		DefaultConfigRelPath: "hysteria/config.yaml",
		ProcessNames:         []string{"hysteria"},
		Installable:          true,
		SupportsSubs:         false,
		Modes: map[NetworkMode]ModeSupportLevel{
			ModeRedirect: SupportSupported,
			ModeTProxy:   SupportSupported,
			ModeMixed:    SupportUnsupported,
			ModeEnhance:  SupportSupported,
			ModeTUN:      SupportUnsupported,
		},
		ModeNotes: map[NetworkMode]string{
			ModeRedirect: "Uses tcpRedirect listener on redir_port",
			ModeTProxy:   "Uses tcpTProxy and udpTProxy listeners on tproxy_port",
			ModeEnhance:  "Uses tcpRedirect (TCP) and udpTProxy (UDP)",
		},
	},
	{
		ID:                   CoreClash,
		BinName:              "clash",
		XClashOption:         "premium",
		Label:                "Clash (Legacy / Premium)",
		Description:          "Legacy Clash binary compatibility slot; upstream Dreamacro repository was deleted",
		Repo:                 "https://github.com/Dreamacro/clash",
		License:              "GPL-3.0 / Proprietary Premium",
		ArchiveFormat:        ArchiveGzip,
		InstallRelPath:       "bin/xclash/premium",
		FallbackRelPaths:     []string{"bin/clash"},
		DefaultConfigRelPath: "clash/config.yaml",
		ProcessNames:         []string{"clash"},
		Installable:          false,
		InstallNotice:        "Upstream Dreamacro/clash release repository was removed; install Mihomo or provide an existing local binary.",
		SupportsSubs:         true,
		Modes: map[NetworkMode]ModeSupportLevel{
			ModeRedirect: SupportConfigDependent,
			ModeTProxy:   SupportConfigDependent,
			ModeMixed:    SupportConfigDependent,
			ModeEnhance:  SupportConfigDependent,
			ModeTUN:      SupportConfigDependent,
		},
	},
}

// GetCoreSpecs returns a copy of all known Box core specifications.
func GetCoreSpecs() []CoreSpec {
	out := make([]CoreSpec, len(coreSpecs))
	copy(out, coreSpecs)
	return out
}

// NormalizeCoreID resolves a Box bin_name + xclash_option pair or UI core name to a canonical CoreID.
func NormalizeCoreID(name, xclashOption string) CoreID {
	n := strings.ToLower(strings.TrimSpace(name))
	opt := strings.ToLower(strings.TrimSpace(xclashOption))

	switch n {
	case "mihomo", "clash.meta":
		return CoreMihomo
	case "clash":
		if opt == "premium" {
			return CoreClash
		}
		return CoreMihomo
	case "sing-box", "singbox":
		return CoreSingBox
	case "xray", "xray-core":
		return CoreXray
	case "v2fly", "v2ray", "v2ray-core":
		return CoreV2fly
	case "hysteria", "hysteria2":
		return CoreHysteria
	default:
		return CoreID(n)
	}
}

// LookupCoreSpec finds a CoreSpec by canonical or legacy name.
func LookupCoreSpec(name, xclashOption string) (CoreSpec, bool) {
	raw := strings.ToLower(strings.TrimSpace(name))
	if raw == "clash" && strings.EqualFold(strings.TrimSpace(xclashOption), "premium") {
		for _, spec := range coreSpecs {
			if spec.ID == CoreClash {
				return spec, true
			}
		}
	}
	id := NormalizeCoreID(name, xclashOption)
	for _, spec := range coreSpecs {
		if spec.ID == id {
			return spec, true
		}
	}
	return CoreSpec{}, false
}

// ValidateCoreNetworkMode checks whether the requested network mode is valid for the selected core.
func ValidateCoreNetworkMode(coreName, xclashOption, modeName string) (ModeSupportLevel, string, error) {
	spec, ok := LookupCoreSpec(coreName, xclashOption)
	if !ok {
		return SupportUnsupported, "", fmt.Errorf("unknown proxy core %q", coreName)
	}
	mode := NetworkMode(strings.ToLower(strings.TrimSpace(modeName)))
	level, exists := spec.Modes[mode]
	if !exists || level == SupportUnsupported {
		var supported []string
		for _, m := range allNetworkModes {
			if l := spec.Modes[m]; l == SupportSupported || l == SupportConfigDependent {
				supported = append(supported, string(m))
			}
		}
		return SupportUnsupported, "", fmt.Errorf(
			"core %s does not support network_mode %q (supported: %s)",
			spec.Label,
			modeName,
			strings.Join(supported, ", "),
		)
	}
	note := ""
	if spec.ModeNotes != nil {
		note = spec.ModeNotes[mode]
	}
	return level, note, nil
}

// DetectTargetABI returns the current device architecture label used for upstream asset selection.
func DetectTargetABI() string {
	if custom := strings.TrimSpace(os.Getenv("BFR_PROXY_ARCH")); custom != "" {
		return custom
	}
	return runtime.GOARCH
}

// ResolveCoreBinaryPath returns the primary and fallback executable paths for a core inside Box base dir.
func ResolveCoreBinaryPath(spec CoreSpec) (primary string, existing string, found bool) {
	base := GetBoxBasePath()
	primary = filepath.Join(base, filepath.FromSlash(spec.InstallRelPath))
	candidates := []string{primary}
	for _, rel := range spec.FallbackRelPaths {
		candidates = append(candidates, filepath.Join(base, filepath.FromSlash(rel)))
	}
	if spec.ID == CoreMihomo || spec.ID == CoreClash {
		candidates = append(candidates, filepath.Join(GetClashBasePath(), "clash"))
	}

	for _, candidate := range candidates {
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
			return primary, candidate, true
		}
	}
	return primary, primary, false
}

// ResolveCoreConfigPath returns the configuration file path for a specific core.
func ResolveCoreConfigPath(spec CoreSpec) (path string, exists bool) {
	base := GetBoxBasePath()
	primary := filepath.Join(base, filepath.FromSlash(spec.DefaultConfigRelPath))
	candidates := []string{primary}

	switch spec.ID {
	case CoreMihomo, CoreClash:
		candidates = append(candidates,
			filepath.Join(base, "config.yaml"),
			filepath.Join(GetClashBasePath(), "config.yaml"),
		)
	case CoreV2fly:
		candidates = append(candidates, filepath.Join(base, "v2fly", "config.yaml"))
	case CoreXray:
		candidates = append(candidates, filepath.Join(base, "xray", "config.yaml"))
	}

	for _, p := range candidates {
		if info, err := os.Stat(p); err == nil && !info.IsDir() {
			return p, true
		}
	}
	return primary, false
}

// BuildCoreCatalog inspects all supported Box cores, installation metadata, config presence, and running PIDs.
func BuildCoreCatalog() []CoreCatalogItem {
	settings, _ := LoadBoxSettings()
	activeID := NormalizeCoreID(settings.BinName, settings.XClashOption)
	state, _ := LoadInstallState()
	abi := DetectTargetABI()
	base := GetBoxBasePath()

	items := make([]CoreCatalogItem, 0, len(coreSpecs))
	for _, spec := range coreSpecs {
		primaryPath, resolvedPath, exists := ResolveCoreBinaryPath(spec)
		cfgPath, cfgExists := ResolveCoreConfigPath(spec)

		item := CoreCatalogItem{
			CoreSpec:      spec,
			Installed:     exists,
			InstalledPath: primaryPath,
			Active:        spec.ID == activeID,
			ConfigPath:    cfgPath,
			ConfigExists:  cfgExists,
			TargetABI:     abi,
		}
		if exists {
			item.InstalledPath = resolvedPath
			if info, err := os.Stat(resolvedPath); err == nil {
				item.SizeBytes = info.Size()
			}
		}

		if rec, ok := state.Cores[string(spec.ID)]; ok {
			item.InstalledVersion = rec.Version
			item.InstalledSource = rec.SourceURL
			item.InstalledAt = rec.InstalledAt
			item.InstalledSHA256 = rec.SHA256
		}

		backupPath := filepath.Join(base, "bin", "backup", string(spec.ID)+".bak")
		if _, err := os.Stat(backupPath); err == nil {
			item.BackupExists = true
		}

		for _, procName := range spec.ProcessNames {
			if pid, running := checkRunning(procName); running {
				item.Running = true
				item.PID = pid
				if pid > 0 {
					item.Memory = getMemoryUsage(pid)
				}
				break
			}
		}

		items = append(items, item)
	}

	return items
}
