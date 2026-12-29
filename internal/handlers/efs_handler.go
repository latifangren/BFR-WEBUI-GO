//go:build !nomodem

package handlers

import (
	"encoding/json"
	"net/http"
	"strings"

	"bfr-webui-go/internal/efs"
	"bfr-webui-go/internal/modem"
)

// HandleEfsStatus returns status metrics and current connection info for Qualcomm EFS2.
func HandleEfsStatus(w http.ResponseWriter, r *http.Request) {
	mgr := efs.GetManager()
	st := mgr.GetStatus()
	st.IsQualcomm = modem.IsQRTRSupported()

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(st)
}

// HandleEfsConnect establishes or tests connection to Qualcomm DIAG service on QRTR.
func HandleEfsConnect(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	mgr := efs.GetManager()
	sess, err := mgr.GetSession()
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusServiceUnavailable)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"ok":    false,
			"error": err.Error(),
		})
		return
	}

	st := mgr.GetStatus()
	st.IsQualcomm = modem.IsQRTRSupported()
	_ = sess

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"ok":     true,
		"status": st,
	})
}

// HandleEfsDisconnect closes the active DIAG connection.
func HandleEfsDisconnect(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	efs.GetManager().Close()
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"ok": true})
}

// HandleEfsReadOnly toggles write protection for the EFS2 filesystem.
func HandleEfsReadOnly(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		ReadOnly bool `json:"readonly"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON body", http.StatusBadRequest)
		return
	}

	efs.GetManager().SetReadOnly(req.ReadOnly)
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"ok":       true,
		"readonly": req.ReadOnly,
	})
}

// HandleEfsSPC sends a 6-digit SPC unlock code to the modem.
func HandleEfsSPC(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		SPC string `json:"spc"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON body", http.StatusBadRequest)
		return
	}

	spc := strings.TrimSpace(req.SPC)
	if spc == "" {
		spc = "000000"
	}

	unlocked, err := efs.GetManager().UnlockSPC(spc)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"ok":    false,
			"error": err.Error(),
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"ok":       true,
		"unlocked": unlocked,
	})
}

// HandleEfsSSR restarts the Qualcomm modem over DIAG Subsystem Restart.
func HandleEfsSSR(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if err := efs.GetManager().RestartModem(); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"ok":    false,
			"error": err.Error(),
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"ok":      true,
		"message": "Qualcomm modem SSR (Subsystem Restart) issued successfully.",
	})
}
