//go:build !nomodem

package handlers

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"

	"bfr-webui-go/internal/efs"
	"bfr-webui-go/internal/logger"
)

// HandleEfsBackup requests modem-generated TAR archive of EFS and streams it as attachment.
func HandleEfsBackup(w http.ResponseWriter, r *http.Request) {
	efsPath := r.URL.Query().Get("path")
	if efsPath == "" {
		efsPath = "/"
	}

	sess, err := efs.GetManager().GetSession()
	if err != nil {
		http.Error(w, err.Error(), http.StatusServiceUnavailable)
		return
	}

	tmpFile, err := os.CreateTemp("", "efs_backup_*.tar")
	if err != nil {
		http.Error(w, "Cannot create temporary file", http.StatusInternalServerError)
		return
	}
	tmpPath := tmpFile.Name()
	tmpFile.Close()
	defer os.Remove(tmpPath)

	bytesWritten, err := sess.DumpImage(efsPath, tmpPath)
	if err != nil {
		http.Error(w, fmt.Sprintf("Backup failed: %v", err), http.StatusInternalServerError)
		return
	}

	f, err := os.Open(tmpPath)
	if err != nil {
		http.Error(w, "Failed to read generated archive", http.StatusInternalServerError)
		return
	}
	defer f.Close()

	w.Header().Set("Content-Disposition", "attachment; filename=\"efs_image.tar\"")
	w.Header().Set("Content-Type", "application/x-tar")
	w.Header().Set("Content-Length", strconv.FormatUint(bytesWritten, 10))
	_, _ = io.Copy(w, f)
}

// HandleEfsBackupList returns the list of auto-created EFS file backups.
func HandleEfsBackupList(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	filterPath := r.URL.Query().Get("path")
	backups, err := efs.ListEfsBackups(filterPath)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": err.Error()})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"ok":      true,
		"backups": backups,
	})
}

// HandleEfsBackupRestore restores a previous backup to EFS.
func HandleEfsBackupRestore(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		ID  string `json:"id"`
		SSR bool   `json:"ssr"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON body", http.StatusBadRequest)
		return
	}

	if req.ID == "" {
		http.Error(w, "Missing 'id' field", http.StatusBadRequest)
		return
	}

	entry, data, err := efs.GetEfsBackup(req.ID)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": err.Error()})
		return
	}

	sess, err := efs.GetManager().GetSession()
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusServiceUnavailable)
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": err.Error()})
		return
	}

	opts := efs.WriteOptions{
		ForceItem: -1,
		Backup:    true,
		Verify:    true,
	}
	writeRes, err := sess.WriteFileWithOptions(entry.OriginalPath, data, 0644, opts)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": err.Error()})
		return
	}

	ssrTriggered := false
	if req.SSR {
		if err := efs.GetManager().RestartModem(); err != nil {
			logger.Get().Warnf("EFS", "Restore succeeded on %s but SSR restart failed: %v", entry.OriginalPath, err)
		} else {
			ssrTriggered = true
		}
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"ok":            true,
		"restored_path": entry.OriginalPath,
		"size":          len(data),
		"verified":      writeRes.Verified,
		"ssr_triggered": ssrTriggered,
	})
}

// HandleEfsBackupDelete removes a single backup entry and its file.
func HandleEfsBackupDelete(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost && r.Method != http.MethodDelete {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON body", http.StatusBadRequest)
		return
	}

	if req.ID == "" {
		http.Error(w, "Missing 'id' field", http.StatusBadRequest)
		return
	}

	if err := efs.DeleteEfsBackup(req.ID); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": err.Error()})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "id": req.ID})
}
