package apps

// Android App Manager — Fase 0 (read-only) + Fase 1 (per-app actions).
//
// Design (see docs/research/apps-manager-spec.md in the recommendation doc):
//   - one owner per domain: this package owns every `pm` / `dumpsys` / /proc
//     interaction; handlers only validate input and call this package.
//   - no shell interpolation: every argument is single-quote escaped by
//     shellQuote before it reaches `su -c`.
//   - destructive operations are jobs (async, with progress + audit log),
//     never a request that hangs waiting for `pm`.
//   - `pm clear` is NEVER used for "clear cache" — see ClearCache in manage.go.

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"sync"
	"time"

	"bfr-webui-go/internal/config"
	"bfr-webui-go/internal/logger"
)

// MaxAPKBytes is the default upload limit for a single APK (512 MiB).
// Override with BFR_APPS_MAX_APK_MB. See install.go.
const MaxAPKBytes = 512 << 20

// AppInfo is one row of the app list. Sizes are only filled by Detail;
// List intentionally stays cheap (no per-package dumpsys).
type AppInfo struct {
	PackageName string `json:"package_name"`
	Label       string `json:"label"`
	ApkPath     string `json:"apk_path,omitempty"`
	IsSystem    bool   `json:"is_system"`
	IsEnabled   bool   `json:"is_enabled"`
	IsProtected bool   `json:"is_protected"`
}

// StorageBreakdown is the per-app size split shown in Settings
// (App size / User data / Cache / Total). Every number names its source:
// du(1) as root. A -1 means "could not be measured on this device",
// never a guessed number.
type StorageBreakdown struct {
	AppBytes   int64 `json:"app_bytes"`
	DataBytes  int64 `json:"data_bytes"`
	CacheBytes int64 `json:"cache_bytes"`
	TotalBytes int64 `json:"total_bytes"`
}

// AppDetail is the full per-package view.
type AppDetail struct {
	AppInfo
	VersionName     string           `json:"version_name,omitempty"`
	VersionCode     int64            `json:"version_code,omitempty"`
	Installer       string           `json:"installer,omitempty"`
	FirstInstall    string           `json:"first_install,omitempty"`
	LastUpdate      string           `json:"last_update,omitempty"`
	DataDir         string           `json:"data_dir,omitempty"`
	PrimaryABI      string           `json:"primary_abi,omitempty"`
	Permissions     []string         `json:"permissions,omitempty"`
	Storage         StorageBreakdown `json:"storage"`
	CacheOnlyMethod string           `json:"cache_only_method,omitempty"`
}

// ProcessInfo is one running process mapped to its package.
type ProcessInfo struct {
	PID         int     `json:"pid"`
	PackageName string  `json:"package_name,omitempty"`
	Name        string  `json:"name"`
	UID         int     `json:"uid"`
	RSSBytes    int64   `json:"rss_bytes"`
	CPUPercent  float64 `json:"cpu_percent"`
	State       string  `json:"state,omitempty"`
}

// Capabilities is the startup probe result. The UI enables/disables buttons
// from this, instead of assuming flags exist on every Android version
// (notably: `pm clear --cache-only` is absent on some Android 9/10 builds,
// including the STB target).
type Capabilities struct {
	RootAvailable       bool      `json:"root_available"`
	PMAvailable         bool      `json:"pm_available"`
	CacheOnlySupported  bool      `json:"cache_only_supported"`
	TrimCachesSupported bool      `json:"trim_caches_supported"`
	AndroidRelease      string    `json:"android_release,omitempty"`
	AndroidSDK          string    `json:"android_sdk,omitempty"`
	ProbedAt            time.Time `json:"probed_at"`
}

// Job is one async write operation (install). Status is one of
// running | done | failed.
type Job struct {
	ID        string    `json:"id"`
	Kind      string    `json:"kind"`
	Package   string    `json:"package,omitempty"`
	Status    string    `json:"status"`
	Progress  string    `json:"progress,omitempty"`
	Output    string    `json:"output,omitempty"`
	Error     string    `json:"error,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	DoneAt    time.Time `json:"done_at,omitempty"`
}

var (
	// rePackageName is the strict allowlist for any package name that
	// reaches a shell command. Anything else is rejected before exec.
	rePackageName = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_]*(\.[a-zA-Z0-9_]+)+$`)
)

var (
	// execSu is the root executor. It is a variable (not a direct call) so
	// tests can stub it; production always uses config.ExecSuTimeout.
	execSu = func(d time.Duration, cmd string) ([]byte, error) {
		return config.ExecSuTimeout(d, cmd)
	}
	// now is stubbed in tests for stable job timestamps.
	now = time.Now
)

// ValidPackageName reports whether pkg is safe to pass to pm/am.
func ValidPackageName(pkg string) bool {
	return rePackageName.MatchString(pkg)
}

func logf(format string, args ...interface{}) {
	logger.Get().Infof("apps", format, args...)
}

func logErrf(format string, args ...interface{}) {
	logger.Get().Errorf("apps", format, args...)
}

// shellQuote wraps s in single quotes, escaping embedded single quotes.
// Every user-influenced argument that reaches `su -c` goes through this.
func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'"'"'`) + "'"
}

// runSu builds `su -c '<cmd> <quoted args...>'` and runs it with a timeout.
// args[0] is the binary (pm, am, cmd, du, ...); the rest are its arguments.
func runSu(timeout time.Duration, args ...string) ([]byte, error) {
	if len(args) == 0 {
		return nil, errors.New("apps: empty command")
	}
	quoted := make([]string, len(args))
	for i, a := range args {
		quoted[i] = shellQuote(a)
	}
	return execSu(timeout, strings.Join(quoted, " "))
}

// runSuRaw runs an already-built shell string via su (pipes / redirects).
// Only used internally with fixed strings — never with user input.
func runSuRaw(timeout time.Duration, cmd string) ([]byte, error) {
	return execSu(timeout, cmd)
}

// successOutput reports whether pm/am output contains a success marker.
func successOutput(out []byte) bool {
	s := string(out)
	return strings.Contains(s, "Success") || strings.Contains(s, "success")
}

func pmError(out []byte, err error) error {
	s := strings.TrimSpace(string(out))
	if s != "" {
		return fmt.Errorf("pm: %s", firstLine(s))
	}
	if err != nil {
		return err
	}
	return errors.New("pm: unknown failure")
}

func firstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return s[:i]
	}
	return s
}

// --- jobs ---

var (
	jobsMu sync.Mutex
	jobs   = make(map[string]*Job)
)

// Keep a bounded history so completed job output does not accumulate for the
// lifetime of the daemon. Running jobs are never evicted.
const maxCompletedJobs = 100

func pruneCompletedJobsLocked() {
	for {
		completed := 0
		var oldestID string
		var oldestDoneAt time.Time
		for id, job := range jobs {
			if job.Status != "done" && job.Status != "failed" {
				continue
			}
			completed++
			if oldestID == "" || job.DoneAt.Before(oldestDoneAt) {
				oldestID = id
				oldestDoneAt = job.DoneAt
			}
		}
		if completed <= maxCompletedJobs {
			return
		}
		delete(jobs, oldestID)
	}
}

func newJob(kind, pkg string) *Job {
	j := &Job{
		ID:        fmt.Sprintf("%s-%d", kind, now().UnixNano()),
		Kind:      kind,
		Package:   pkg,
		Status:    "running",
		CreatedAt: now(),
	}
	jobsMu.Lock()
	jobs[j.ID] = j
	jobsMu.Unlock()
	return j
}

func finishJob(j *Job, output string, err error) {
	jobsMu.Lock()
	defer jobsMu.Unlock()
	j.Output = output
	if err != nil {
		j.Status = "failed"
		j.Error = err.Error()
	} else {
		j.Status = "done"
	}
	j.DoneAt = now()
	pruneCompletedJobsLocked()
}

func setJobProgress(j *Job, progress string) {
	jobsMu.Lock()
	j.Progress = progress
	jobsMu.Unlock()
}

// GetJob returns a copy of a job by id, or nil.
func GetJob(id string) *Job {
	jobsMu.Lock()
	defer jobsMu.Unlock()
	j, ok := jobs[id]
	if !ok {
		return nil
	}
	cp := *j
	return &cp
}
