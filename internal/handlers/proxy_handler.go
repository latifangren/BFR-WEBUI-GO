package handlers

import (
	"encoding/json"
	"net/http"

	"bfr-webui-go/internal/logger"
	"bfr-webui-go/internal/proxy"
)

type proxyControlRequest struct {
	Action string `json:"action"` // "start", "stop", "restart", "switch_core"
	Core   string `json:"core"`   // "mihomo", "sing-box", "clash"
	Mode   string `json:"mode"`   // "rule", "global", "direct"
}

type watchdogRequest struct {
	Enable bool `json:"enable"`
}

func HandleProxyStatus(w http.ResponseWriter, r *http.Request) {
	cores := proxy.DetectCores()
	catalog := proxy.BuildCoreCatalog()
	mode := proxy.GetMode()
	wd := proxy.GetWatchdog()
	boxSettings, _ := proxy.LoadBoxSettings()
	version, _ := proxy.GetClashVersion()
	if version == "" {
		activeID := proxy.NormalizeCoreID(boxSettings.BinName, boxSettings.XClashOption)
		for _, item := range catalog {
			if item.ID == activeID && item.InstalledVersion != "" {
				version = item.InstalledVersion
				break
			}
		}
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"cores":         cores,
		"catalog":       catalog,
		"runtime_state": proxy.LoadRuntimeState(),
		"mode":          mode,
		"watchdog":      wd,
		"box_settings":  boxSettings,
		"version":       version,
		"config_path":   proxy.DetectConfigPath(),
		"target_abi":    proxy.DetectTargetABI(),
	})
}

func HandleProxyNetworkState(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method == http.MethodGet {
		settings, _ := proxy.LoadBoxSettings()
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"network_state": proxy.GetNetworkControlState(settings), "settings": settings})
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var settings proxy.BoxSettings
	if err := json.NewDecoder(r.Body).Decode(&settings); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"error": "Invalid network policy settings"})
		return
	}
	if err := proxy.SaveBoxSettings(settings); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"error": err.Error()})
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]interface{}{"success": true, "network_state": proxy.GetNetworkControlState(settings)})
}

func HandleProxyControl(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req proxyControlRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"error": "Invalid payload"})
		return
	}

	// 1. Switch active core binary across all Box engines
	if req.Action == "switch_core" && req.Core != "" {
		spec, ok := proxy.LookupCoreSpec(req.Core, "")
		if !ok {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"error": "Unknown core " + req.Core})
			return
		}
		settings, _ := proxy.LoadBoxSettings()
		settings.BinName = string(spec.ID)
		if spec.XClashOption != "" {
			settings.XClashOption = spec.XClashOption
		}
		if _, _, err := proxy.ValidateCoreNetworkMode(settings.BinName, settings.XClashOption, settings.NetworkMode); err != nil {
			// Auto-adjust to TPROXY when switching to a core that requires TPROXY (e.g. Xray, v2fly)
			settings.NetworkMode = string(proxy.ModeTProxy)
		}
		if err := proxy.SaveBoxSettings(settings); err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusInternalServerError)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"error": err.Error()})
			return
		}
		_ = proxy.ControlService("restart")
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"success":      true,
			"message":      "Core switched to " + spec.Label,
			"box_settings": settings,
		})
		return
	}

	// 2. Routing Mode (Rule / Global / Direct)
	if req.Mode != "" {
		validModes := map[string]bool{
			"rule":   true,
			"global": true,
			"direct": true,
			"script": true,
		}
		if !validModes[req.Mode] {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"error": "invalid mode; must be one of: rule, global, direct, script"})
			return
		}
		err := proxy.SetMode(req.Mode)
		if err == nil {
			logger.Get().Infof("proxy", "Proxy mode set to %s", req.Mode)
		}
	}

	// 3. Service Lifecycle Control (start, stop, restart)
	if req.Action != "" && req.Action != "switch_core" {
		err := proxy.ControlService(req.Action)
		if err != nil {
			logger.Get().Errorf("proxy", "Control action %s failed: %v", req.Action, err)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusInternalServerError)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"error": err.Error()})
			return
		}
		logger.Get().Infof("proxy", "Proxy service action %s completed", req.Action)
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"action":  req.Action,
		"mode":    req.Mode,
	})
}

func HandleProxyLogs(w http.ResponseWriter, r *http.Request) {
	proxy.StreamLogs(w, r)
}

func HandleProxyWatchdog(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"enabled": proxy.GetWatchdog(),
		})
		return
	}

	if r.Method == http.MethodPost {
		var req watchdogRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"error": "Invalid payload"})
			return
		}
		proxy.SetWatchdog(req.Enable)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"success": true,
			"enabled": proxy.GetWatchdog(),
		})
	}
}
