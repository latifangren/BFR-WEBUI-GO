package apps

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"bfr-webui-go/internal/config"
)

// Install — single-APK install (Fase 1).
//
// Flow: handler saves the uploaded file to the staging dir, then calls
// StartInstall, which validates the file and runs `pm install` in a
// goroutine as a Job. The HTTP request returns immediately with the job id;
// the frontend polls /api/apps/jobs.
//
// Split bundles (.apks / .xapk) are rejected here with a clear error —
// they need session-based install (install-create/write/commit) in Fase 2.

func stagingDir(jobID string) string {
	return filepath.Join(config.GetPersistentDataDir(), "apps-staging", jobID)
}

func backupDir() string {
	return filepath.Join(config.GetPersistentDataDir(), "apps-backup")
}

func backupPath(pkg string) (string, error) {
	dir := backupDir()
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", err
	}
	// Fixed name per package (overwritten on re-backup); pkg is validated.
	return filepath.Join(dir, pkg+".apk"), nil
}

// MaxAPKBytesForUpload returns the configured APK size limit in bytes.
func MaxAPKBytesForUpload() int64 {
	if v := os.Getenv("BFR_APPS_MAX_APK_MB"); v != "" {
		if mb, err := strconv.ParseInt(strings.TrimSpace(v), 10, 64); err == nil && mb > 0 && mb <= 2048 {
			return mb << 20
		}
	}
	return MaxAPKBytes
}

// StagingPath returns the on-disk path where the handler must save the
// uploaded APK for the given job id. The filename is fixed to install.apk
// (the original name is never used as a path — it is untrusted input).
func StagingPath(jobID string) string {
	return filepath.Join(stagingDir(jobID), "install.apk")
}

// NewInstallJob creates a job id + staging dir for an upload.
// The caller (handler) saves the file to StagingPath(id) afterwards.
func NewInstallJob() (*Job, error) {
	j := newJob("install", "")
	if err := os.MkdirAll(stagingDir(j.ID), 0755); err != nil {
		finishJob(j, "", err)
		return nil, err
	}
	return j, nil
}

// FailInstallUpload records an upload failure and removes any partially staged APK.
func FailInstallUpload(j *Job, err error) {
	if j == nil || err == nil {
		return
	}
	_ = os.RemoveAll(stagingDir(j.ID))
	finishJob(j, "", err)
}

// ValidateAPKFile checks magic bytes + extension of a staged file.
// It rejects split bundles explicitly (Fase 2), instead of letting pm
// fail with a cryptic error.
func ValidateAPKFile(path string) error {
	lower := strings.ToLower(path)
	if strings.HasSuffix(lower, ".apks") || strings.HasSuffix(lower, ".xapk") {
		return fmt.Errorf("apps: split bundles (.apks/.xapk) are not supported yet (Fase 2) — install a single .apk")
	}
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	var magic [4]byte
	if _, err := io.ReadFull(f, magic[:]); err != nil {
		return fmt.Errorf("apps: file too small to be an APK")
	}
	// ZIP magic: PK\x03\x04
	if magic[0] != 'P' || magic[1] != 'K' || magic[2] != 0x03 || magic[3] != 0x04 {
		return fmt.Errorf("apps: not an APK file (missing ZIP magic)")
	}
	return nil
}

func stageAPKForPackageManager(src string) (string, error) {
	input, err := os.Open(src)
	if err != nil {
		return "", err
	}
	defer input.Close()

	output, err := os.CreateTemp("/data/local/tmp", "bfr-install-*.apk")
	if err != nil {
		return "", fmt.Errorf("apps: create Package Manager staging file: %w", err)
	}
	path := output.Name()
	keep := false
	defer func() {
		if !keep {
			_ = output.Close()
			_ = os.Remove(path)
		}
	}()

	if _, err := io.Copy(output, input); err != nil {
		return "", fmt.Errorf("apps: copy APK to Package Manager staging: %w", err)
	}
	if err := output.Sync(); err != nil {
		return "", fmt.Errorf("apps: sync Package Manager staging file: %w", err)
	}
	if err := output.Chmod(0644); err != nil {
		return "", fmt.Errorf("apps: set Package Manager staging permissions: %w", err)
	}
	if err := output.Close(); err != nil {
		return "", fmt.Errorf("apps: close Package Manager staging file: %w", err)
	}
	keep = true
	return path, nil
}

// StartInstall validates the staged APK and runs pm install in the
// background. It also refuses to install when free space is below
// 2x the APK size (STB internal storage is only 8 GB).
func StartInstall(j *Job, grantAll bool) {
	go func() {
		defer func() {
			// Always clean the staging dir — success or failure.
			_ = os.RemoveAll(stagingDir(j.ID))
			invalidateListCache()
		}()
		setJobProgress(j, "validating")
		path := StagingPath(j.ID)
		if err := ValidateAPKFile(path); err != nil {
			finishJob(j, "", err)
			logErrf("install job %s validation failed: %v", j.ID, err)
			return
		}
		if st, err := os.Stat(path); err == nil {
			if free := freeSpaceBytes(filepath.Dir(path)); free > 0 && free < st.Size()*2 {
				err := fmt.Errorf("apps: not enough free space (need %d MB, have %d MB)", st.Size()*2/(1024*1024), free/(1024*1024))
				finishJob(j, "", err)
				return
			}
		}
		setJobProgress(j, "preparing Package Manager staging")
		pmPath, err := stageAPKForPackageManager(path)
		if err != nil {
			finishJob(j, "", err)
			logErrf("install job %s staging failed: %v", j.ID, err)
			return
		}
		defer os.Remove(pmPath)
		setJobProgress(j, "installing")
		args := []string{"pm", "install", "-r"}
		if grantAll {
			args = append(args, "-g")
		}
		args = append(args, pmPath)
		out, err := runSu(installTimeout, args...)
		output := strings.TrimSpace(string(out))
		if err != nil || !successOutput(out) {
			// pm prints e.g. "Failure [INSTALL_FAILED_...]" — keep it verbatim.
			installErr := pmError(out, err)
			finishJob(j, output, installErr)
			logErrf("install job %s failed: %v", j.ID, installErr)
			return
		}
		finishJob(j, output, nil)
		logf("install job %s succeeded: %s", j.ID, output)
	}()
}

// freeSpaceBytes returns free bytes of the filesystem holding path,
// or -1 when it cannot be determined.
func freeSpaceBytes(path string) int64 {
	// du/df via su is the only reliable source on Android; use `df -k`.
	out, err := runSu(procTimeout, "df", "-k", path)
	if err != nil {
		return -1
	}
	for _, line := range strings.Split(string(out), "\n") {
		fields := strings.Fields(line)
		// df -k: <fs> <1K-blocks> <used> <available> <use%> <mounted>
		if len(fields) >= 4 && strings.HasPrefix(fields[0], "/") {
			if kb, err := strconv.ParseInt(fields[3], 10, 64); err == nil {
				return kb * 1024
			}
		}
	}
	// Fallback: second line regardless of fs name.
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	if len(lines) >= 2 {
		fields := strings.Fields(lines[1])
		if len(fields) >= 4 {
			if kb, err := strconv.ParseInt(fields[3], 10, 64); err == nil {
				return kb * 1024
			}
		}
	}
	return -1
}
