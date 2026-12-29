package proxy

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const (
	// maxCoreArchiveBytes caps a single proxy core download at 64 MiB.
	maxCoreArchiveBytes = 64 << 20
	// maxCoreBinaryBytes caps an extracted core executable at 96 MiB.
	maxCoreBinaryBytes = 96 << 20
	// maxCoreJobs retained in memory for WebUI polling.
	maxCoreJobs = 32
)

// CoreInstallRecord stores provenance for a core binary installed on-demand through BFR WebUI.
type CoreInstallRecord struct {
	CoreID      string `json:"core_id"`
	Version     string `json:"version"`
	ABI         string `json:"abi"`
	SourceURL   string `json:"source_url"`
	InstalledAt string `json:"installed_at"`
	SHA256      string `json:"sha256"`
	SizeBytes   int64  `json:"size_bytes"`
}

// InstallState persists installed core provenance inside the Box directory.
type InstallState struct {
	Cores map[string]CoreInstallRecord `json:"cores"`
}

// CoreJobStatus represents an asynchronous or synchronous core install/update/remove operation.
type CoreJobStatus struct {
	ID          string `json:"id"`
	CoreID      string `json:"core_id"`
	Action      string `json:"action"` // "install", "remove", "rollback"
	State       string `json:"state"`  // "running", "succeeded", "failed"
	Step        string `json:"step"`
	Version     string `json:"version,omitempty"`
	SourceURL   string `json:"source_url,omitempty"`
	BytesTotal  int64  `json:"bytes_total,omitempty"`
	BytesDone   int64  `json:"bytes_done,omitempty"`
	SHA256      string `json:"sha256,omitempty"`
	Error       string `json:"error,omitempty"`
	StartedAt   string `json:"started_at"`
	CompletedAt string `json:"completed_at,omitempty"`
}

var (
	coreHTTPClient = &http.Client{
		Timeout: 2 * time.Minute,
	}

	coreJobsMu    sync.RWMutex
	coreJobs      = make(map[string]*CoreJobStatus)
	coreJobOrder  []string
	activeCoreJob = make(map[string]string) // coreID -> running jobID
)

// SetCoreHTTPClientForTest overrides the HTTP client used by the core installer in tests.
func SetCoreHTTPClientForTest(client *http.Client) func() {
	prev := coreHTTPClient
	coreHTTPClient = client
	return func() {
		coreHTTPClient = prev
	}
}

func getInstallStatePath() string {
	return filepath.Join(GetBoxBasePath(), "run", "bfr_cores_state.json")
}

// LoadInstallState reads the installed core provenance file.
func LoadInstallState() (InstallState, error) {
	st := InstallState{
		Cores: make(map[string]CoreInstallRecord),
	}
	data, err := os.ReadFile(getInstallStatePath())
	if err != nil {
		if os.IsNotExist(err) {
			return st, nil
		}
		return st, err
	}
	if err := json.Unmarshal(data, &st); err != nil {
		return InstallState{Cores: make(map[string]CoreInstallRecord)}, err
	}
	if st.Cores == nil {
		st.Cores = make(map[string]CoreInstallRecord)
	}
	return st, nil
}

// SaveInstallState atomically writes the installed core provenance file.
func SaveInstallState(st InstallState) error {
	path := getInstallStatePath()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// GetCoreJobs returns recent core installation jobs, newest first.
func GetCoreJobs() []CoreJobStatus {
	coreJobsMu.RLock()
	defer coreJobsMu.RUnlock()

	out := make([]CoreJobStatus, 0, len(coreJobOrder))
	for i := len(coreJobOrder) - 1; i >= 0; i-- {
		if job, ok := coreJobs[coreJobOrder[i]]; ok {
			out = append(out, *job)
		}
	}
	return out
}

// GetCoreJob returns a single job by ID.
func GetCoreJob(id string) (CoreJobStatus, bool) {
	coreJobsMu.RLock()
	defer coreJobsMu.RUnlock()
	job, ok := coreJobs[id]
	if !ok {
		return CoreJobStatus{}, false
	}
	return *job, true
}

func createCoreJob(coreID, action string) (*CoreJobStatus, error) {
	coreJobsMu.Lock()
	defer coreJobsMu.Unlock()

	if runningID, exists := activeCoreJob[coreID]; exists {
		if job, ok := coreJobs[runningID]; ok && job.State == "running" {
			return nil, fmt.Errorf("core %s already has an active job (%s)", coreID, runningID)
		}
	}

	id := fmt.Sprintf("corejob-%d", time.Now().UnixNano())
	job := &CoreJobStatus{
		ID:        id,
		CoreID:    coreID,
		Action:    action,
		State:     "running",
		Step:      "initializing",
		StartedAt: time.Now().UTC().Format(time.RFC3339),
	}

	coreJobs[id] = job
	coreJobOrder = append(coreJobOrder, id)
	activeCoreJob[coreID] = id

	for len(coreJobOrder) > maxCoreJobs {
		oldest := coreJobOrder[0]
		coreJobOrder = coreJobOrder[1:]
		if oldJob, ok := coreJobs[oldest]; ok && oldJob.State == "running" {
			coreJobOrder = append(coreJobOrder, oldest)
			break
		}
		delete(coreJobs, oldest)
	}

	return job, nil
}

func updateCoreJob(id string, fn func(job *CoreJobStatus)) {
	coreJobsMu.Lock()
	defer coreJobsMu.Unlock()
	if job, ok := coreJobs[id]; ok {
		fn(job)
		if job.State == "succeeded" || job.State == "failed" {
			delete(activeCoreJob, job.CoreID)
		}
	}
}

// StartCoreInstallJob launches an asynchronous on-demand download & atomic installation of a Box core.
func StartCoreInstallJob(coreName, version string) (CoreJobStatus, error) {
	spec, ok := LookupCoreSpec(coreName, "")
	if !ok {
		return CoreJobStatus{}, fmt.Errorf("unknown proxy core %q", coreName)
	}
	if !spec.Installable {
		msg := spec.InstallNotice
		if msg == "" {
			msg = fmt.Sprintf("core %s is not installable from upstream releases", spec.ID)
		}
		return CoreJobStatus{}, errors.New(msg)
	}

	job, err := createCoreJob(string(spec.ID), "install")
	if err != nil {
		return CoreJobStatus{}, err
	}
	snapshot := *job

	go func(jobID string, sp CoreSpec, requestedVersion string) {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
		defer cancel()

		rec, err := InstallCoreSync(ctx, sp.ID, requestedVersion, func(step string, done, total int64, ver, src string) {
			updateCoreJob(jobID, func(j *CoreJobStatus) {
				j.Step = step
				j.BytesDone = done
				j.BytesTotal = total
				if ver != "" {
					j.Version = ver
				}
				if src != "" {
					j.SourceURL = src
				}
			})
		})

		updateCoreJob(jobID, func(j *CoreJobStatus) {
			j.CompletedAt = time.Now().UTC().Format(time.RFC3339)
			if err != nil {
				j.State = "failed"
				j.Step = "failed"
				j.Error = err.Error()
				return
			}
			j.State = "succeeded"
			j.Step = "installed"
			j.Version = rec.Version
			j.SourceURL = rec.SourceURL
			j.SHA256 = rec.SHA256
			j.BytesDone = rec.SizeBytes
			j.BytesTotal = rec.SizeBytes
		})
	}(job.ID, spec, version)

	return snapshot, nil
}

// InstallCoreSync downloads, verifies, extracts, backs up any previous binary, and atomically installs a core.
func InstallCoreSync(
	ctx context.Context,
	coreID CoreID,
	version string,
	progress func(step string, done, total int64, version, sourceURL string),
) (CoreInstallRecord, error) {
	spec, ok := LookupCoreSpec(string(coreID), "")
	if !ok {
		return CoreInstallRecord{}, fmt.Errorf("unknown proxy core %q", coreID)
	}
	if !spec.Installable {
		msg := spec.InstallNotice
		if msg == "" {
			msg = fmt.Sprintf("core %s cannot be installed automatically", spec.ID)
		}
		return CoreInstallRecord{}, errors.New(msg)
	}

	abi := DetectTargetABI()
	resolvedVersion := strings.TrimSpace(version)
	if resolvedVersion == "" || strings.EqualFold(resolvedVersion, "latest") {
		if progress != nil {
			progress("fetching_release", 0, 0, "", "")
		}
		var err error
		resolvedVersion, err = FetchLatestCoreVersion(ctx, spec)
		if err != nil {
			return CoreInstallRecord{}, err
		}
	}

	assetURL, cleanVer, err := ResolveCoreAssetURL(spec, resolvedVersion, abi)
	if err != nil {
		return CoreInstallRecord{}, err
	}
	if progress != nil {
		progress("downloading", 0, 0, cleanVer, assetURL)
	}

	base := GetBoxBasePath()
	stagingDir := filepath.Join(base, "run", "staging")
	if err := os.MkdirAll(stagingDir, 0755); err != nil {
		return CoreInstallRecord{}, fmt.Errorf("failed to create staging dir: %w", err)
	}

	archiveFile, err := os.CreateTemp(stagingDir, fmt.Sprintf("%s-archive-*", spec.ID))
	if err != nil {
		return CoreInstallRecord{}, fmt.Errorf("failed to create staging archive: %w", err)
	}
	archivePath := archiveFile.Name()
	defer func() {
		_ = archiveFile.Close()
		_ = os.Remove(archivePath)
	}()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, assetURL, nil)
	if err != nil {
		return CoreInstallRecord{}, err
	}
	req.Header.Set("User-Agent", "BFR-WebUI-Go")

	resp, err := coreHTTPClient.Do(req)
	if err != nil {
		return CoreInstallRecord{}, fmt.Errorf("download failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return CoreInstallRecord{}, fmt.Errorf("upstream download returned HTTP %d", resp.StatusCode)
	}
	if resp.ContentLength > maxCoreArchiveBytes {
		return CoreInstallRecord{}, fmt.Errorf("release asset exceeds %d MiB safety limit", maxCoreArchiveBytes>>20)
	}

	var downloaded int64
	buf := make([]byte, 32*1024)
	limited := io.LimitReader(resp.Body, maxCoreArchiveBytes+1)
	for {
		n, readErr := limited.Read(buf)
		if n > 0 {
			downloaded += int64(n)
			if downloaded > maxCoreArchiveBytes {
				return CoreInstallRecord{}, fmt.Errorf("release asset exceeds %d MiB safety limit", maxCoreArchiveBytes>>20)
			}
			if _, wErr := archiveFile.Write(buf[:n]); wErr != nil {
				return CoreInstallRecord{}, wErr
			}
			if progress != nil {
				progress("downloading", downloaded, resp.ContentLength, cleanVer, assetURL)
			}
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			return CoreInstallRecord{}, fmt.Errorf("error reading download stream: %w", readErr)
		}
	}
	if err := archiveFile.Close(); err != nil {
		return CoreInstallRecord{}, err
	}

	if progress != nil {
		progress("extracting", downloaded, downloaded, cleanVer, assetURL)
	}

	targetPath, existingPath, hadExisting := ResolveCoreBinaryPath(spec)
	if err := os.MkdirAll(filepath.Dir(targetPath), 0755); err != nil {
		return CoreInstallRecord{}, fmt.Errorf("failed to create binary directory: %w", err)
	}

	stagedBinFile, err := os.CreateTemp(filepath.Dir(targetPath), fmt.Sprintf(".%s-bin-*", spec.ID))
	if err != nil {
		return CoreInstallRecord{}, fmt.Errorf("failed to create staged binary: %w", err)
	}
	stagedBinPath := stagedBinFile.Name()
	_ = stagedBinFile.Close()
	defer func() {
		_ = os.Remove(stagedBinPath)
	}()

	if err := extractCoreBinary(spec, archivePath, stagedBinPath); err != nil {
		return CoreInstallRecord{}, err
	}

	hashHex, sizeBytes, err := validateExtractedExecutable(stagedBinPath)
	if err != nil {
		return CoreInstallRecord{}, err
	}
	if err := os.Chmod(stagedBinPath, 0755); err != nil {
		return CoreInstallRecord{}, fmt.Errorf("failed to chmod executable: %w", err)
	}

	// Backup previous binary before atomic replacement, mirroring box.tool backup behavior.
	if hadExisting {
		backupDir := filepath.Join(base, "bin", "backup")
		if err := os.MkdirAll(backupDir, 0755); err == nil {
			backupPath := filepath.Join(backupDir, string(spec.ID)+".bak")
			_ = copyFileContents(existingPath, backupPath, 0755)
		}
	}

	if progress != nil {
		progress("installing", sizeBytes, sizeBytes, cleanVer, assetURL)
	}

	if err := os.Rename(stagedBinPath, targetPath); err != nil {
		return CoreInstallRecord{}, fmt.Errorf("atomic install failed: %w", err)
	}

	// Ensure default config directory exists without overwriting user configs.
	cfgPath, _ := ResolveCoreConfigPath(spec)
	_ = os.MkdirAll(filepath.Dir(cfgPath), 0755)

	rec := CoreInstallRecord{
		CoreID:      string(spec.ID),
		Version:     cleanVer,
		ABI:         normalizeABI(abi),
		SourceURL:   assetURL,
		InstalledAt: time.Now().UTC().Format(time.RFC3339),
		SHA256:      hashHex,
		SizeBytes:   sizeBytes,
	}

	state, _ := LoadInstallState()
	state.Cores[string(spec.ID)] = rec
	_ = SaveInstallState(state)

	return rec, nil
}

// UninstallCore removes an installed core binary (while preserving user configuration files).
func UninstallCore(coreName string) error {
	spec, ok := LookupCoreSpec(coreName, "")
	if !ok {
		return fmt.Errorf("unknown proxy core %q", coreName)
	}

	for _, proc := range spec.ProcessNames {
		if pid, running := checkRunning(proc); running && pid > 0 {
			return fmt.Errorf("core %s is currently running (PID %d); stop the proxy service before removing it", spec.Label, pid)
		}
	}

	primary, existing, found := ResolveCoreBinaryPath(spec)
	if !found {
		return fmt.Errorf("core %s is not installed", spec.Label)
	}

	if err := os.Remove(existing); err != nil && !os.IsNotExist(err) {
		return err
	}
	if primary != existing {
		_ = os.Remove(primary)
	}

	state, err := LoadInstallState()
	if err == nil {
		delete(state.Cores, string(spec.ID))
		_ = SaveInstallState(state)
	}
	return nil
}

// RestoreCoreBackup restores a previously backed-up core binary if available.
func RestoreCoreBackup(coreName string) error {
	spec, ok := LookupCoreSpec(coreName, "")
	if !ok {
		return fmt.Errorf("unknown proxy core %q", coreName)
	}
	base := GetBoxBasePath()
	backupPath := filepath.Join(base, "bin", "backup", string(spec.ID)+".bak")
	if _, err := os.Stat(backupPath); err != nil {
		return fmt.Errorf("no backup binary available for %s", spec.Label)
	}

	targetPath, _, _ := ResolveCoreBinaryPath(spec)
	if err := os.MkdirAll(filepath.Dir(targetPath), 0755); err != nil {
		return err
	}
	tmpPath := targetPath + ".restore.tmp"
	if err := copyFileContents(backupPath, tmpPath, 0755); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}
	return os.Rename(tmpPath, targetPath)
}
