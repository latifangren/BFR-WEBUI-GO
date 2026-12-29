package handlers

import (
	"encoding/json"
	"net/http"

	"bfr-webui-go/internal/proxy"
)

func HandleProxyCores(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method == http.MethodGet {
		settings, _ := proxy.LoadBoxSettings()
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"catalog":      proxy.BuildCoreCatalog(),
			"jobs":         proxy.GetCoreJobs(),
			"box_settings": settings,
			"target_abi":   proxy.DetectTargetABI(),
		})
		return
	}

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Action  string `json:"action"`  // "install", "remove", "rollback"
		Core    string `json:"core"`    // "mihomo", "sing-box", "xray", "v2fly", "hysteria"
		Version string `json:"version"` // optional version or "latest"
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Core == "" {
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"error": "Invalid core management payload"})
		return
	}

	switch req.Action {
	case "install", "update", "":
		job, err := proxy.StartCoreInstallJob(req.Core, req.Version)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"success": false,
				"error":   err.Error(),
			})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"success": true,
			"job":     job,
		})

	case "remove", "uninstall":
		if err := proxy.UninstallCore(req.Core); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"success": false,
				"error":   err.Error(),
			})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"success": true,
			"catalog": proxy.BuildCoreCatalog(),
		})

	case "rollback":
		if err := proxy.RestoreCoreBackup(req.Core); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"success": false,
				"error":   err.Error(),
			})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"success": true,
			"catalog": proxy.BuildCoreCatalog(),
		})

	default:
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error":   "unknown action; must be install, remove, or rollback",
		})
	}
}

func HandleProxyCoreJobs(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if id := r.URL.Query().Get("id"); id != "" {
		job, ok := proxy.GetCoreJob(id)
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"error": "job not found"})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"job":     job,
			"catalog": proxy.BuildCoreCatalog(),
		})
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"jobs":    proxy.GetCoreJobs(),
		"catalog": proxy.BuildCoreCatalog(),
	})
}
