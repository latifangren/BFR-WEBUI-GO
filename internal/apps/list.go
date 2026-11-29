package apps

import (
	"errors"
	"sort"
	"strings"
	"sync"
	"time"
)

var errInvalidPackage = errors.New("apps: invalid package name")

const (
	listTimeout    = 10 * time.Second
	detailTimeout  = 5 * time.Second
	procTimeout    = 5 * time.Second
	pmTimeout      = 30 * time.Second
	installTimeout = 120 * time.Second
)

// humanizePackageName mirrors internal/proxy's label fallback: the last
// segment of the package name, capitalised. The real label (from the APK
// manifest) is Fase 2 work; until then the package name is always shown
// next to the label so nothing is misidentified.
func humanizePackageName(pkg string) string {
	parts := strings.Split(pkg, ".")
	last := parts[len(parts)-1]
	if len(last) > 1 {
		return strings.ToUpper(last[:1]) + last[1:]
	}
	return last
}

// parsePackageList parses `pm list packages` output (one `package:<name>`
// per line) into a set. Tolerates blank lines and `package:` prefixes.
func parsePackageList(out string) map[string]bool {
	set := make(map[string]bool)
	for _, line := range strings.Split(out, "\n") {
		pkg := strings.TrimPrefix(strings.TrimSpace(line), "package:")
		if pkg != "" {
			set[pkg] = true
		}
	}
	return set
}

// parsePackageListF parses `pm list packages -f` output:
//
//	package:/data/app/~~abc/base.apk=com.example.app
//
// Returns package -> apk path.
func parsePackageListF(out string) map[string]string {
	m := make(map[string]string)
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		line = strings.TrimPrefix(line, "package:")
		if line == "" {
			continue
		}
		if i := strings.LastIndex(line, "="); i >= 0 {
			m[line[i+1:]] = line[:i]
		}
	}
	return m
}

// parsePackageUIDs parses `pm list packages -U` output:
//
//	package:com.example.app uid:10123
func parsePackageUIDs(out string) map[int]string {
	m := make(map[int]string)
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		line = strings.TrimPrefix(line, "package:")
		// <pkg> uid:<uid>
		fields := strings.Fields(line)
		if len(fields) != 2 {
			continue
		}
		uidStr := strings.TrimPrefix(fields[1], "uid:")
		if n, err := parseInt(uidStr); err == nil {
			m[n] = fields[0]
		}
	}
	return m
}

func parseInt(s string) (int, error) {
	n := 0
	neg := false
	if strings.HasPrefix(s, "-") {
		neg = true
		s = s[1:]
	}
	if s == "" {
		return 0, errors.New("empty int")
	}
	for _, c := range s {
		if c < '0' || c > '9' {
			return 0, errors.New("not an int")
		}
		n = n*10 + int(c-'0')
	}
	if neg {
		n = -n
	}
	return n, nil
}

// --- list cache (15s, same TTL family as sysinfo) ---

var (
	listCacheMu sync.Mutex
	listCache   []AppInfo
	listCacheAt time.Time
)

func invalidateListCache() {
	listCacheMu.Lock()
	listCacheAt = time.Time{}
	listCacheMu.Unlock()
}

// List returns all installed apps (user first, then alphabetical by label).
// It runs three cheap pm calls and merges them — no per-package dumpsys,
// so a 300-app device stays fast. Results are cached for 15 seconds.
func List() ([]AppInfo, error) {
	listCacheMu.Lock()
	if !listCacheAt.IsZero() && time.Since(listCacheAt) < 15*time.Second && listCache != nil {
		cp := make([]AppInfo, len(listCache))
		copy(cp, listCache)
		listCacheMu.Unlock()
		return cp, nil
	}
	listCacheMu.Unlock()

	allOut, err := runSu(listTimeout, "pm", "list", "packages", "-f")
	if err != nil && len(allOut) == 0 {
		return nil, pmError(allOut, err)
	}
	userOut, _ := runSu(listTimeout, "pm", "list", "packages", "-3")
	disabledOut, _ := runSu(listTimeout, "pm", "list", "packages", "-d")

	apps := buildAppList(string(allOut), string(userOut), string(disabledOut))

	listCacheMu.Lock()
	listCache = apps
	listCacheAt = time.Now()
	listCacheMu.Unlock()
	return apps, nil
}

// buildAppList is the pure merge step, unit-tested from fixtures.
func buildAppList(allF, user, disabled string) []AppInfo {
	paths := parsePackageListF(allF)
	userSet := parsePackageList(user)
	disabledSet := parsePackageList(disabled)

	apps := make([]AppInfo, 0, len(paths))
	for pkg, apkPath := range paths {
		apps = append(apps, AppInfo{
			PackageName: pkg,
			Label:       humanizePackageName(pkg),
			ApkPath:     apkPath,
			IsSystem:    !userSet[pkg],
			IsEnabled:   !disabledSet[pkg],
			IsProtected: IsProtected(pkg),
		})
	}
	// user apps first, then alphabetical by label, then package name.
	sortApps(apps)
	return apps
}

func sortApps(apps []AppInfo) {
	// user apps first, then alphabetical by label, then package name.
	sort.Slice(apps, func(i, j int) bool {
		if apps[i].IsSystem != apps[j].IsSystem {
			return !apps[i].IsSystem
		}
		if apps[i].Label != apps[j].Label {
			return apps[i].Label < apps[j].Label
		}
		return apps[i].PackageName < apps[j].PackageName
	})
}
