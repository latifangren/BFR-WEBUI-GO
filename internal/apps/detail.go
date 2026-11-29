package apps

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Detail returns the full per-package view. It is deliberately one package
// at a time: `dumpsys package <pkg>` is expensive, so List never calls it.
func Detail(pkg string) (*AppDetail, error) {
	if !ValidPackageName(pkg) {
		return nil, errInvalidPackage
	}
	// Base row from the list (cheap, cached).
	var base *AppInfo
	if apps, err := List(); err == nil {
		for i := range apps {
			if apps[i].PackageName == pkg {
				base = &apps[i]
				break
			}
		}
	}
	if base == nil {
		return nil, fmt.Errorf("apps: package %s is not installed", pkg)
	}
	d := &AppDetail{AppInfo: *base, Storage: StorageBreakdown{AppBytes: -1, DataBytes: -1, CacheBytes: -1, TotalBytes: -1}}

	out, err := runSu(detailTimeout, "dumpsys", "package", pkg)
	if err != nil && len(out) == 0 {
		return nil, pmError(out, err)
	}
	parseDumpsysPackage(string(out), d)

	// Sizes via du as root (toybox du -sk, KiB). Each failure leaves -1
	// instead of a guessed number.
	d.Storage = measureStorage(d)
	if caps := ProbeCapabilitiesCached(); caps.CacheOnlySupported {
		d.CacheOnlyMethod = "pm clear --cache-only"
	} else {
		d.CacheOnlyMethod = "root cache-dir delete"
	}
	return d, nil
}

// measureStorage measures APK dir, data dir and cache dir with du -sk.
func measureStorage(d *AppDetail) StorageBreakdown {
	s := StorageBreakdown{AppBytes: -1, DataBytes: -1, CacheBytes: -1, TotalBytes: -1}
	if d.ApkPath != "" {
		// APK lives in /data/app/<dir>/base.apk — measure its directory
		// (covers split APKs in the same dir) but not the whole /data/app.
		if dir := apkDir(d.ApkPath); dir != "" {
			if kb, err := duKB(dir); err == nil {
				s.AppBytes = kb * 1024
			}
		}
	}
	dataDir := d.DataDir
	if dataDir == "" {
		dataDir = "/data/data/" + d.PackageName
	}
	if kb, err := duKB(dataDir); err == nil {
		s.DataBytes = kb * 1024
	}
	cacheDir := strings.TrimSuffix(dataDir, "/") + "/cache"
	if kb, err := duKB(cacheDir); err == nil {
		s.CacheBytes = kb * 1024
		// data dir already includes cache; report data excluding cache.
		if s.DataBytes >= s.CacheBytes {
			s.DataBytes -= s.CacheBytes
		}
	}
	if s.AppBytes >= 0 && s.DataBytes >= 0 && s.CacheBytes >= 0 {
		s.TotalBytes = s.AppBytes + s.DataBytes + s.CacheBytes
	}
	return s
}

func apkDir(apkPath string) string {
	if i := strings.LastIndex(apkPath, "/"); i > 0 {
		return apkPath[:i]
	}
	return ""
}

// duKB runs `du -sk <path>` as root and parses the KiB number.
// A missing directory returns an error (caller keeps -1).
func duKB(path string) (int64, error) {
	out, err := runSu(detailTimeout, "du", "-sk", path)
	if err != nil {
		return 0, err
	}
	fields := strings.Fields(string(out))
	if len(fields) == 0 {
		return 0, fmt.Errorf("apps: empty du output for %s", path)
	}
	return strconv.ParseInt(fields[0], 10, 64)
}

var (
	reVersionName  = regexp.MustCompile(`(?m)^\s*versionName=(\S+)`)
	reVersionCode  = regexp.MustCompile(`(?m)^\s*versionCode=(\d+)`)
	reInstaller    = regexp.MustCompile(`(?m)^\s*(?:installerPackageName|installInitiator)=(\S+)`)
	reCodePath     = regexp.MustCompile(`(?m)^\s*codePath=(\S+)`)
	reDataDir      = regexp.MustCompile(`(?m)^\s*dataDir=(\S+)`)
	reDataPath     = regexp.MustCompile(`(?m)^\s*dataPath=(\S+)`)
	rePrimaryABI   = regexp.MustCompile(`(?m)^\s*primaryCpuAbi=(\S+)`)
	reFirstInstall = regexp.MustCompile(`(?m)^\s*firstInstallTime=(\S+)`)
	reLastUpdate   = regexp.MustCompile(`(?m)^\s*lastUpdateTime=(\S+)`)
)

// parseDumpsysPackage extracts the fields Detail needs from
// `dumpsys package <pkg>`. Pure function — unit-tested from fixtures.
func parseDumpsysPackage(out string, d *AppDetail) {
	if m := reVersionName.FindStringSubmatch(out); m != nil {
		d.VersionName = m[1]
	}
	if m := reVersionCode.FindStringSubmatch(out); m != nil {
		if v, err := strconv.ParseInt(m[1], 10, 64); err == nil {
			d.VersionCode = v
		}
	}
	if m := reInstaller.FindStringSubmatch(out); m != nil {
		d.Installer = m[1]
	}
	if m := reCodePath.FindStringSubmatch(out); m != nil && d.ApkPath == "" {
		d.ApkPath = m[1]
	}
	if m := reDataDir.FindStringSubmatch(out); m != nil {
		d.DataDir = m[1]
	} else if m := reDataPath.FindStringSubmatch(out); m != nil {
		d.DataDir = m[1]
	}
	if m := rePrimaryABI.FindStringSubmatch(out); m != nil {
		d.PrimaryABI = m[1]
	}
	if m := reFirstInstall.FindStringSubmatch(out); m != nil {
		d.FirstInstall = formatDumpTime(m[1])
	}
	if m := reLastUpdate.FindStringSubmatch(out); m != nil {
		d.LastUpdate = formatDumpTime(m[1])
	}
	// Granted permissions live under "grantedPermissions:" in the dump.
	d.Permissions = parseGrantedPermissions(out)
}

func formatDumpTime(s string) string {
	// dumpsys prints RFC3339-ish times already; keep as-is unless it is a
	// raw epoch millis value.
	if ms, err := strconv.ParseInt(s, 10, 64); err == nil && ms > 1_000_000_000_000 {
		return time.UnixMilli(ms).Format(time.RFC3339)
	}
	return s
}

// parseGrantedPermissions collects permission names listed after a
// "grantedPermissions:" header until the next blank-ish / non-indented line.
func parseGrantedPermissions(out string) []string {
	var perms []string
	inSection := false
	for _, line := range strings.Split(out, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "grantedPermissions:") {
			inSection = true
			continue
		}
		if inSection {
			if trimmed == "" || (!strings.HasPrefix(line, " ") && !strings.HasPrefix(line, "\t")) {
				break
			}
			// Lines look like "  android.permission.INTERNET: granted=true"
			name := trimmed
			if i := strings.Index(name, ":"); i >= 0 {
				name = name[:i]
			}
			if name != "" {
				perms = append(perms, name)
			}
		}
	}
	return perms
}
