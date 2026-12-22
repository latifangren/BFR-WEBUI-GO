package proxy

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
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

// ResolveCoreAssetURL builds the official upstream asset URL and archive format for a core, version, and ABI.
// Equivalent to box.tool:upkernel asset resolution, implemented in native Go.
func ResolveCoreAssetURL(spec CoreSpec, version, abi string) (assetURL string, cleanVersion string, err error) {
	if !spec.Installable {
		msg := spec.InstallNotice
		if msg == "" {
			msg = fmt.Sprintf("core %s cannot be downloaded automatically", spec.ID)
		}
		return "", "", errors.New(msg)
	}

	cleanVersion = strings.TrimSpace(version)
	if cleanVersion == "" {
		return "", "", errors.New("empty release version")
	}

	normABI := normalizeABI(abi)
	if normABI == "" {
		return "", "", fmt.Errorf("unsupported architecture %q", abi)
	}

	switch spec.ID {
	case CoreMihomo:
		if !strings.HasPrefix(cleanVersion, "v") && !strings.HasPrefix(cleanVersion, "alpha-") {
			cleanVersion = "v" + cleanVersion
		}
		archLabel, platform := mihomoArchPlatform(normABI)
		filename := fmt.Sprintf("mihomo-%s-%s-%s.gz", platform, archLabel, cleanVersion)
		return fmt.Sprintf("%s/%s/%s", strings.TrimRight(spec.DownloadBase, "/"), url.PathEscape(cleanVersion), filename), cleanVersion, nil

	case CoreSingBox:
		if !strings.HasPrefix(cleanVersion, "v") {
			cleanVersion = "v" + cleanVersion
		}
		verNoV := strings.TrimPrefix(cleanVersion, "v")
		archLabel, platform := singBoxArchPlatform(normABI)
		filename := fmt.Sprintf("sing-box-%s-%s-%s.tar.gz", verNoV, platform, archLabel)
		return fmt.Sprintf("%s/%s/%s", strings.TrimRight(spec.DownloadBase, "/"), url.PathEscape(cleanVersion), filename), cleanVersion, nil

	case CoreXray, CoreV2fly:
		if !strings.HasPrefix(cleanVersion, "v") {
			cleanVersion = "v" + cleanVersion
		}
		binPrefix := "Xray"
		if spec.ID == CoreV2fly {
			binPrefix = "v2ray"
		}
		zipName, err := xrayV2flyArchiveName(binPrefix, normABI)
		if err != nil {
			return "", "", err
		}
		return fmt.Sprintf("%s/%s/%s", strings.TrimRight(spec.DownloadBase, "/"), url.PathEscape(cleanVersion), zipName), cleanVersion, nil

	case CoreHysteria:
		verNoV := strings.TrimPrefix(cleanVersion, "app/v")
		verNoV = strings.TrimPrefix(verNoV, "v")
		cleanVersion = "v" + verNoV
		archLabel, _ := singBoxArchPlatform(normABI)
		filename := fmt.Sprintf("hysteria-android-%s", archLabel)
		if normABI != "arm64" && normABI != "arm" {
			filename = fmt.Sprintf("hysteria-linux-%s", archLabel)
		}
		return fmt.Sprintf("%s/app%%2Fv%s/%s", strings.TrimRight(spec.DownloadBase, "/"), url.PathEscape(verNoV), filename), cleanVersion, nil

	default:
		return "", "", fmt.Errorf("unsupported core %q", spec.ID)
	}
}

func normalizeABI(abi string) string {
	switch strings.ToLower(strings.TrimSpace(abi)) {
	case "arm64", "aarch64", "arm64-v8a", "arm64-v8":
		return "arm64"
	case "arm", "armv7", "armv7l", "armv8l", "armeabi-v7a":
		return "arm"
	case "amd64", "x86_64":
		return "amd64"
	case "386", "i386", "i686", "x86":
		return "386"
	default:
		return ""
	}
}

func mihomoArchPlatform(normABI string) (arch string, platform string) {
	switch normABI {
	case "arm64":
		return "arm64-v8", "android"
	case "arm":
		return "armv7", "linux"
	case "amd64":
		return "amd64", "linux"
	case "386":
		return "386", "linux"
	default:
		return normABI, "linux"
	}
}

func singBoxArchPlatform(normABI string) (arch string, platform string) {
	switch normABI {
	case "arm64":
		return "arm64", "android"
	case "arm":
		return "armv7", "linux"
	case "amd64":
		return "amd64", "linux"
	case "386":
		return "386", "linux"
	default:
		return normABI, "linux"
	}
}

func xrayV2flyArchiveName(prefix, normABI string) (string, error) {
	switch normABI {
	case "arm64":
		return prefix + "-android-arm64-v8a.zip", nil
	case "arm":
		return prefix + "-linux-arm32-v7a.zip", nil
	case "amd64":
		return prefix + "-linux-64.zip", nil
	case "386":
		return prefix + "-linux-32.zip", nil
	default:
		return "", fmt.Errorf("unsupported ABI %q for %s", normABI, prefix)
	}
}

// FetchLatestCoreVersion queries the allowlisted GitHub release metadata endpoint for a core.
func FetchLatestCoreVersion(ctx context.Context, spec CoreSpec) (string, error) {
	if spec.ReleaseAPI == "" {
		return "", fmt.Errorf("no release API configured for %s", spec.ID)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, spec.ReleaseAPI, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "BFR-WebUI-Go")

	resp, err := coreHTTPClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to fetch release metadata: %w", err)
	}
	if resp.StatusCode == http.StatusForbidden {
		resp.Body.Close()
		if version, fallbackErr := fetchLatestReleaseTagFromPage(ctx, spec); fallbackErr == nil {
			return version, nil
		} else {
			return "", fmt.Errorf("release metadata returned HTTP 403 and GitHub release-page fallback failed: %w", fallbackErr)
		}
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		defer resp.Body.Close()
		return "", fmt.Errorf("release metadata returned HTTP %d", resp.StatusCode)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return "", err
	}

	var single struct {
		TagName string `json:"tag_name"`
	}
	if err := json.Unmarshal(body, &single); err == nil && strings.TrimSpace(single.TagName) != "" {
		return normalizeReleaseTag(spec.ID, single.TagName), nil
	}

	var list []struct {
		TagName string `json:"tag_name"`
	}
	if err := json.Unmarshal(body, &list); err == nil && len(list) > 0 && strings.TrimSpace(list[0].TagName) != "" {
		return normalizeReleaseTag(spec.ID, list[0].TagName), nil
	}

	return "", errors.New("could not parse tag_name from release metadata")
}

func fetchLatestReleaseTagFromPage(ctx context.Context, spec CoreSpec) (string, error) {
	apiURL, err := url.Parse(spec.ReleaseAPI)
	if err != nil || apiURL.Scheme != "https" || !strings.EqualFold(apiURL.Hostname(), "api.github.com") {
		return "", errors.New("release API is not an allowlisted GitHub endpoint")
	}
	apiParts := strings.Split(strings.Trim(apiURL.Path, "/"), "/")
	if len(apiParts) != 5 || apiParts[0] != "repos" || apiParts[3] != "releases" || apiParts[4] != "latest" {
		return "", errors.New("release API path is not a latest-release endpoint")
	}
	repoURL, err := url.Parse(spec.Repo)
	if err != nil || repoURL.Scheme != "https" || !strings.EqualFold(repoURL.Hostname(), "github.com") {
		return "", errors.New("core repository is not an allowlisted GitHub URL")
	}
	repoParts := strings.Split(strings.Trim(repoURL.Path, "/"), "/")
	if len(repoParts) != 2 || !strings.EqualFold(apiParts[1], repoParts[0]) || !strings.EqualFold(apiParts[2], repoParts[1]) {
		return "", errors.New("release API and core repository do not match")
	}

	pageURL := "https://github.com/" + url.PathEscape(repoParts[0]) + "/" + url.PathEscape(repoParts[1]) + "/releases/latest"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, pageURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "BFR-WebUI-Go")

	var tag string
	pageClient := *coreHTTPClient
	pageClient.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if len(via) >= 5 {
			return errors.New("too many redirects while resolving latest release")
		}
		if req.URL.Scheme != "https" || !strings.EqualFold(req.URL.Hostname(), "github.com") || req.URL.User != nil {
			return errors.New("redirect to an untrusted GitHub release host refused")
		}
		parts := strings.Split(strings.Trim(req.URL.Path, "/"), "/")
		if len(parts) >= 4 && parts[0] != "" && parts[1] != "" && parts[2] == "releases" && parts[3] == "latest" && len(parts) == 4 {
			return nil // GitHub may redirect renamed repositories before redirecting to the release tag.
		}
		if len(parts) < 5 || parts[0] == "" || parts[1] == "" || parts[2] != "releases" || parts[3] != "tag" {
			return errors.New("GitHub latest-release redirect did not identify a release tag")
		}
		for _, segment := range parts[4:] {
			if segment == "" {
				return errors.New("GitHub latest-release redirect contained an empty tag segment")
			}
		}
		tag, err = url.PathUnescape(strings.Join(parts[4:], "/"))
		if err != nil || strings.TrimSpace(tag) == "" {
			return errors.New("GitHub latest-release redirect contained an invalid tag")
		}
		return http.ErrUseLastResponse
	}
	resp, err := pageClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if tag != "" {
		return normalizeReleaseTag(spec.ID, tag), nil
	}
	return "", fmt.Errorf("GitHub release page returned HTTP %d without a latest-release tag redirect", resp.StatusCode)
}

func normalizeReleaseTag(id CoreID, tag string) string {
	t := strings.TrimSpace(tag)
	if id == CoreHysteria {
		t = strings.TrimPrefix(t, "app/")
	}
	return t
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

func extractCoreBinary(spec CoreSpec, archivePath, destPath string) error {
	switch spec.ArchiveFormat {
	case ArchiveRaw:
		return copyFileContents(archivePath, destPath, 0755)
	case ArchiveGzip:
		return extractGzipBinary(archivePath, destPath)
	case ArchiveTarGz:
		return extractTarGzBinary(spec, archivePath, destPath)
	case ArchiveZip:
		return extractZipBinary(spec, archivePath, destPath)
	default:
		return fmt.Errorf("unsupported archive format %q", spec.ArchiveFormat)
	}
}

func extractGzipBinary(archivePath, destPath string) error {
	in, err := os.Open(archivePath)
	if err != nil {
		return err
	}
	defer in.Close()

	gz, err := gzip.NewReader(in)
	if err != nil {
		return fmt.Errorf("invalid gzip archive: %w", err)
	}
	defer gz.Close()

	return writeLimitedExecutable(gz, destPath)
}

func extractTarGzBinary(spec CoreSpec, archivePath, destPath string) error {
	in, err := os.Open(archivePath)
	if err != nil {
		return err
	}
	defer in.Close()

	gz, err := gzip.NewReader(in)
	if err != nil {
		return fmt.Errorf("invalid tar.gz archive: %w", err)
	}
	defer gz.Close()

	expectedName := expectedArchiveBinaryName(spec)
	tr := tar.NewReader(gz)
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("error reading tar archive: %w", err)
		}
		if hdr.Typeflag != tar.TypeReg {
			continue
		}
		cleanName := filepath.Clean(hdr.Name)
		if strings.HasPrefix(cleanName, "..") {
			return errors.New("unsafe path traversal in tar archive")
		}
		if filepath.Base(cleanName) == expectedName {
			return writeLimitedExecutable(tr, destPath)
		}
	}
	return fmt.Errorf("binary %q not found inside tar.gz archive", expectedName)
}

func extractZipBinary(spec CoreSpec, archivePath, destPath string) error {
	zr, err := zip.OpenReader(archivePath)
	if err != nil {
		return fmt.Errorf("invalid zip archive: %w", err)
	}
	defer zr.Close()

	expectedName := expectedArchiveBinaryName(spec)
	for _, f := range zr.File {
		if f.FileInfo().IsDir() {
			continue
		}
		cleanName := filepath.Clean(f.Name)
		if strings.HasPrefix(cleanName, "..") {
			return errors.New("unsafe path traversal in zip archive")
		}
		if strings.EqualFold(filepath.Base(cleanName), expectedName) {
			rc, err := f.Open()
			if err != nil {
				return err
			}
			defer rc.Close()
			return writeLimitedExecutable(rc, destPath)
		}
	}
	return fmt.Errorf("binary %q not found inside zip archive", expectedName)
}

func expectedArchiveBinaryName(spec CoreSpec) string {
	switch spec.ID {
	case CoreSingBox:
		return "sing-box"
	case CoreXray:
		return "xray"
	case CoreV2fly:
		return "v2ray"
	case CoreHysteria:
		return "hysteria"
	default:
		return string(spec.ID)
	}
}

func writeLimitedExecutable(r io.Reader, destPath string) error {
	out, err := os.OpenFile(destPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0755)
	if err != nil {
		return err
	}
	defer out.Close()

	n, err := io.Copy(out, io.LimitReader(r, maxCoreBinaryBytes+1))
	if err != nil {
		return err
	}
	if n > maxCoreBinaryBytes {
		return fmt.Errorf("extracted binary exceeds %d MiB safety limit", maxCoreBinaryBytes>>20)
	}
	if n == 0 {
		return errors.New("extracted binary is empty")
	}
	return out.Close()
}

func validateExtractedExecutable(path string) (sha256Hex string, size int64, err error) {
	f, err := os.Open(path)
	if err != nil {
		return "", 0, err
	}
	defer f.Close()

	header := make([]byte, 4)
	if _, err := io.ReadFull(f, header); err != nil {
		return "", 0, fmt.Errorf("extracted file is too small to be a valid executable: %w", err)
	}
	// Verify ELF magic (\x7fELF) so corrupted HTML/error bodies are never installed as root binaries.
	if !bytes.Equal(header, []byte{0x7f, 'E', 'L', 'F'}) {
		return "", 0, errors.New("extracted file is not a valid ELF binary")
	}

	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return "", 0, err
	}
	h := sha256.New()
	n, err := io.Copy(h, f)
	if err != nil {
		return "", 0, err
	}
	return hex.EncodeToString(h.Sum(nil)), n, nil
}

func copyFileContents(src, dst string, perm os.FileMode) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, perm)
	if err != nil {
		return err
	}
	defer out.Close()

	if _, err := io.Copy(out, in); err != nil {
		return err
	}
	return out.Close()
}
