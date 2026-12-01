package handlers

// Android App Manager handlers — Fase 0 (read-only) + Fase 1 (per-app actions).
//
// Conventions follow the existing handlers: GET on a POST endpoint returns
// 405, bad JSON returns 400 with {"error": ...}, success is
// {"success": true, ...}. Install is the only multipart endpoint and is
// exempt from the 1 MB body cap in router.go (M-1), with its own 512 MB
// limit enforced in internal/apps.

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"bfr-webui-go/internal/apps"
	"bfr-webui-go/internal/logger"
)

func writeAppsJSON(w http.ResponseWriter, code int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(payload)
}

func appsError(w http.ResponseWriter, code int, err error) {
	writeAppsJSON(w, code, map[string]interface{}{"error": err.Error()})
}

func requirePost(w http.ResponseWriter, r *http.Request) bool {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return false
	}
	return true
}

type packageRequest struct {
	Package  string `json:"package"`
	KeepData bool   `json:"keep_data,omitempty"`
	GrantAll bool   `json:"grant_all,omitempty"`
	Confirm  string `json:"confirm,omitempty"`
}

func decodePackageRequest(w http.ResponseWriter, r *http.Request) (packageRequest, bool) {
	var req packageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		appsError(w, http.StatusBadRequest, fmt.Errorf("invalid request payload"))
		return req, false
	}
	if !apps.ValidPackageName(req.Package) {
		appsError(w, http.StatusBadRequest, fmt.Errorf("invalid package name"))
		return req, false
	}
	return req, true
}

func runPackageAction(w http.ResponseWriter, r *http.Request, action func(string) error) {
	if !requirePost(w, r) {
		return
	}
	req, ok := decodePackageRequest(w, r)
	if !ok {
		return
	}
	if err := action(req.Package); err != nil {
		appsError(w, http.StatusInternalServerError, err)
		return
	}
	writeAppsJSON(w, http.StatusOK, map[string]interface{}{"success": true, "package": req.Package})
}

// HandleAppsList — GET /api/apps/list
func HandleAppsList(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	list, err := apps.List()
	if err != nil {
		appsError(w, http.StatusInternalServerError, err)
		return
	}
	// Optional server-side filters (search is also done in the UI).
	filter := strings.ToLower(r.URL.Query().Get("filter"))
	search := strings.ToLower(r.URL.Query().Get("search"))
	out := make([]apps.AppInfo, 0, len(list))
	for _, a := range list {
		switch filter {
		case "user":
			if a.IsSystem {
				continue
			}
		case "system":
			if !a.IsSystem {
				continue
			}
		case "disabled":
			if a.IsEnabled {
				continue
			}
		}
		if search != "" && !strings.Contains(strings.ToLower(a.PackageName), search) && !strings.Contains(strings.ToLower(a.Label), search) {
			continue
		}
		out = append(out, a)
	}
	writeAppsJSON(w, http.StatusOK, map[string]interface{}{"apps": out, "total": len(out)})
}

// HandleAppsDetail — GET /api/apps/detail?package=<pkg>
func HandleAppsDetail(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	pkg := r.URL.Query().Get("package")
	if !apps.ValidPackageName(pkg) {
		appsError(w, http.StatusBadRequest, fmt.Errorf("invalid package name"))
		return
	}
	d, err := apps.Detail(pkg)
	if err != nil {
		appsError(w, http.StatusInternalServerError, err)
		return
	}
	writeAppsJSON(w, http.StatusOK, d)
}

// HandleAppsProcesses — GET /api/apps/processes
func HandleAppsProcesses(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	procs, err := apps.Processes()
	if err != nil {
		appsError(w, http.StatusInternalServerError, err)
		return
	}
	writeAppsJSON(w, http.StatusOK, map[string]interface{}{"processes": procs, "total": len(procs)})
}

// HandleAppsCapabilities — GET /api/apps/capabilities
func HandleAppsCapabilities(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	writeAppsJSON(w, http.StatusOK, apps.ProbeCapabilitiesCached())
}

// HandleAppsInstall — POST /api/apps/install (multipart, field "apk").
// Returns {"success": true, "job_id": ...} immediately; the install runs
// as a job — poll GET /api/apps/jobs?job=<id>.
func HandleAppsInstall(w http.ResponseWriter, r *http.Request) {
	if !requirePost(w, r) {
		return
	}
	// Cap the in-memory part at 32 MB; the rest spools to disk.
	// The total body is capped below at the configured APK limit.
	r.Body = http.MaxBytesReader(w, r.Body, apps.MaxAPKBytesForUpload())
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		if r.MultipartForm != nil {
			_ = r.MultipartForm.RemoveAll()
		}
		appsError(w, http.StatusBadRequest, fmt.Errorf("failed to parse form: %w", err))
		return
	}
	if r.MultipartForm != nil {
		defer func() { _ = r.MultipartForm.RemoveAll() }()
	}
	file, header, err := r.FormFile("apk")
	if err != nil {
		appsError(w, http.StatusBadRequest, fmt.Errorf("no APK file uploaded (field \"apk\")"))
		return
	}
	defer file.Close()
	if header.Size > apps.MaxAPKBytesForUpload() {
		appsError(w, http.StatusBadRequest, fmt.Errorf("APK too large: %d MB (limit %d MB)", header.Size/(1024*1024), apps.MaxAPKBytesForUpload()/(1024*1024)))
		return
	}

	grantAll := r.FormValue("grant_all") == "true"
	job, err := apps.NewInstallJob()
	if err != nil {
		appsError(w, http.StatusInternalServerError, err)
		return
	}
	dest := apps.StagingPath(job.ID)
	out, err := os.Create(dest)
	if err != nil {
		apps.FailInstallUpload(job, err)
		appsError(w, http.StatusInternalServerError, err)
		return
	}
	if _, err := io.Copy(out, file); err != nil {
		_ = out.Close()
		apps.FailInstallUpload(job, err)
		appsError(w, http.StatusInternalServerError, err)
		return
	}
	if err := out.Close(); err != nil {
		apps.FailInstallUpload(job, err)
		appsError(w, http.StatusInternalServerError, err)
		return
	}
	logger.Get().Infof("apps", "APK upload received for install job %s (%s, %d bytes)", job.ID, header.Filename, header.Size)
	apps.StartInstall(job, grantAll)
	writeAppsJSON(w, http.StatusOK, map[string]interface{}{"success": true, "job_id": job.ID})
}

// HandleAppsJob — GET /api/apps/jobs?job=<id>
func HandleAppsJob(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	job := apps.GetJob(r.URL.Query().Get("job"))
	if job == nil {
		appsError(w, http.StatusNotFound, fmt.Errorf("job not found"))
		return
	}
	writeAppsJSON(w, http.StatusOK, job)
}

// HandleAppsUninstall — POST /api/apps/uninstall {"package", "keep_data"?}
func HandleAppsUninstall(w http.ResponseWriter, r *http.Request) {
	if !requirePost(w, r) {
		return
	}
	req, ok := decodePackageRequest(w, r)
	if !ok {
		return
	}
	if err := apps.Uninstall(req.Package, req.KeepData); err != nil {
		appsError(w, http.StatusInternalServerError, err)
		return
	}
	writeAppsJSON(w, http.StatusOK, map[string]interface{}{"success": true, "package": req.Package})
}

// HandleAppsDisable — POST /api/apps/disable {"package"}
func HandleAppsDisable(w http.ResponseWriter, r *http.Request) {
	runPackageAction(w, r, apps.Disable)
}

// HandleAppsEnable — POST /api/apps/enable {"package"}
func HandleAppsEnable(w http.ResponseWriter, r *http.Request) {
	runPackageAction(w, r, apps.Enable)
}

// HandleAppsForceStop — POST /api/apps/force-stop {"package"}
func HandleAppsForceStop(w http.ResponseWriter, r *http.Request) {
	runPackageAction(w, r, apps.ForceStop)
}

// HandleAppsLaunch — POST /api/apps/launch {"package"}
func HandleAppsLaunch(w http.ResponseWriter, r *http.Request) {
	runPackageAction(w, r, apps.Launch)
}

// HandleAppsClearCache — POST /api/apps/clear-cache {"package"}
// Cache only. This never calls `pm clear` without --cache-only.
func HandleAppsClearCache(w http.ResponseWriter, r *http.Request) {
	runPackageAction(w, r, apps.ClearCache)
}

// HandleAppsClearData — POST /api/apps/clear-data {"package", "confirm"}
// confirm must equal the package name (typed confirmation in the UI).
func HandleAppsClearData(w http.ResponseWriter, r *http.Request) {
	if !requirePost(w, r) {
		return
	}
	req, ok := decodePackageRequest(w, r)
	if !ok {
		return
	}
	if req.Confirm != req.Package {
		appsError(w, http.StatusBadRequest, fmt.Errorf("clear-data requires confirm to equal the package name"))
		return
	}
	if err := apps.ClearData(req.Package); err != nil {
		appsError(w, http.StatusInternalServerError, err)
		return
	}
	writeAppsJSON(w, http.StatusOK, map[string]interface{}{"success": true, "package": req.Package})
}

// HandleAppsBackup — GET /api/apps/backup?package=<pkg>
// Streams the installed APK as a download (base APK only, Fase 1).
func HandleAppsBackup(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	pkg := r.URL.Query().Get("package")
	if !apps.ValidPackageName(pkg) {
		appsError(w, http.StatusBadRequest, fmt.Errorf("invalid package name"))
		return
	}
	path, err := apps.BackupAPK(pkg)
	if err != nil {
		appsError(w, http.StatusInternalServerError, err)
		return
	}
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", filepath.Base(path)))
	http.ServeFile(w, r, path)
}
