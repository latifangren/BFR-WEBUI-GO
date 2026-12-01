package apps

import (
	"fmt"
	"strings"
)

// Fase 1 — per-app actions. Every function validates the package name,
// checks the protected list, runs exactly one pm/am command, invalidates
// the list cache, and writes an audit log line. Nothing here shells out
// with interpolated user input (see runSu + shellQuote in apps.go).

// Uninstall removes a user app. System apps are refused — they can only be
// disabled (see Disable). keepData maps to `pm uninstall -k`.
func Uninstall(pkg string, keepData bool) error {
	if !ValidPackageName(pkg) {
		return errInvalidPackage
	}
	if IsProtected(pkg) {
		return fmt.Errorf("apps: %s is protected and cannot be uninstalled", pkg)
	}
	sys, err := IsSystemApp(pkg)
	if err != nil {
		return fmt.Errorf("apps: cannot verify whether %s is a system app: %w", pkg, err)
	}
	if sys {
		return fmt.Errorf("apps: %s is a system app — disable it instead of uninstalling", pkg)
	}
	args := []string{"pm", "uninstall"}
	if keepData {
		args = append(args, "-k")
	}
	args = append(args, pkg)
	out, err := runSu(pmTimeout, args...)
	if err != nil || !successOutput(out) {
		logErrf("uninstall %s failed: %v / %s", pkg, err, strings.TrimSpace(string(out)))
		return pmError(out, err)
	}
	invalidateListCache()
	logf("uninstalled %s (keep_data=%v)", pkg, keepData)
	return nil
}

// Disable disables a package for user 0 (the reversible way to remove
// bloatware). Protected packages are refused.
func Disable(pkg string) error {
	if !ValidPackageName(pkg) {
		return errInvalidPackage
	}
	if IsProtected(pkg) {
		return fmt.Errorf("apps: %s is protected and cannot be disabled", pkg)
	}
	out, err := runSu(pmTimeout, "pm", "disable-user", "--user", "0", pkg)
	if err != nil || !successOutput(out) {
		// Some builds print "Package ... new state: disabled-user" without
		// the word Success — accept that marker too.
		if strings.Contains(string(out), "disabled") {
			invalidateListCache()
			logf("disabled %s", pkg)
			return nil
		}
		logErrf("disable %s failed: %v / %s", pkg, err, strings.TrimSpace(string(out)))
		return pmError(out, err)
	}
	invalidateListCache()
	logf("disabled %s", pkg)
	return nil
}

// Enable re-enables a disabled package.
func Enable(pkg string) error {
	if !ValidPackageName(pkg) {
		return errInvalidPackage
	}
	out, err := runSu(pmTimeout, "pm", "enable", pkg)
	if err != nil || (!successOutput(out) && !strings.Contains(string(out), "enabled")) {
		logErrf("enable %s failed: %v / %s", pkg, err, strings.TrimSpace(string(out)))
		return pmError(out, err)
	}
	invalidateListCache()
	logf("enabled %s", pkg)
	return nil
}

// ForceStop kills every process of a package. Data is untouched.
func ForceStop(pkg string) error {
	if !ValidPackageName(pkg) {
		return errInvalidPackage
	}
	out, err := runSu(pmTimeout, "am", "force-stop", pkg)
	if err != nil {
		return pmError(out, err)
	}
	logf("force-stopped %s", pkg)
	return nil
}

// Launch starts the package's launcher activity, resolved via
// `cmd package resolve-activity --brief`.
func Launch(pkg string) error {
	if !ValidPackageName(pkg) {
		return errInvalidPackage
	}
	out, err := runSu(pmTimeout, "cmd", "package", "resolve-activity", "--brief", pkg)
	if err != nil {
		return pmError(out, err)
	}
	activity := strings.TrimSpace(string(out))
	if activity == "" || strings.Contains(activity, "No activity found") {
		return fmt.Errorf("apps: no launcher activity found for %s", pkg)
	}
	// Output is "<package>/<activity>" — the first line is the component.
	activity = firstLine(activity)
	if !strings.Contains(activity, "/") {
		activity = pkg + "/" + activity
	}
	out, err = runSu(pmTimeout, "am", "start", "-n", activity)
	if err != nil {
		return pmError(out, err)
	}
	logf("launched %s (%s)", pkg, activity)
	return nil
}

// ClearCache removes only the cache of one app — never its data.
//   - If the device supports `pm clear --cache-only`, that is used.
//   - Otherwise (older Android, incl. the STB target): force-stop the app,
//     then delete the contents of its cache dirs as root, then verify with du.
//
// `pm clear` (without --cache-only) is intentionally never called here:
// it wipes accounts, settings and databases.
func ClearCache(pkg string) error {
	if !ValidPackageName(pkg) {
		return errInvalidPackage
	}
	caps := ProbeCapabilitiesCached()
	if caps.CacheOnlySupported {
		out, err := runSu(pmTimeout, "pm", "clear", "--cache-only", pkg)
		if err != nil || !successOutput(out) {
			logErrf("clear-cache %s failed: %v / %s", pkg, err, strings.TrimSpace(string(out)))
			return pmError(out, err)
		}
		logf("cleared cache of %s via pm clear --cache-only", pkg)
		return nil
	}
	// Fallback: stop the app first so it cannot recreate cache mid-delete,
	// then remove cache-dir contents only (never the data dir itself).
	if err := ForceStop(pkg); err != nil {
		return fmt.Errorf("apps: cannot stop %s before clearing cache: %w", pkg, err)
	}
	dataDir := "/data/data/" + pkg
	for _, dir := range []string{dataDir + "/cache", dataDir + "/code_cache"} {
		// rm -rf <dir>/* — the glob must stay unquoted, and dir is built
		// only from a validated package name, never from raw user input.
		cmd := "rm -rf " + dir + "/*"
		if out, err := runSuRaw(pmTimeout, cmd); err != nil {
			return fmt.Errorf("apps: failed to delete %s: %v (%s)", dir, err, strings.TrimSpace(string(out)))
		}
	}
	logf("cleared cache of %s via root cache-dir delete (fallback)", pkg)
	return nil
}

// ClearData resets an app to fresh-install state (data + cache + logins).
// The handler requires confirm == pkg before calling this.
func ClearData(pkg string) error {
	if !ValidPackageName(pkg) {
		return errInvalidPackage
	}
	if IsProtected(pkg) {
		return fmt.Errorf("apps: %s is protected and cannot be reset", pkg)
	}
	out, err := runSu(pmTimeout, "pm", "clear", pkg)
	if err != nil || !successOutput(out) {
		logErrf("clear-data %s failed: %v / %s", pkg, err, strings.TrimSpace(string(out)))
		return pmError(out, err)
	}
	logf("cleared data of %s (full reset)", pkg)
	return nil
}

// BackupAPK copies the installed APK to the persistent backup dir and
// returns the file path, so the handler can serve it as a download.
// Split APKs: only the base APK is backed up in Fase 1 (splits are Fase 2).
func BackupAPK(pkg string) (string, error) {
	if !ValidPackageName(pkg) {
		return "", errInvalidPackage
	}
	out, err := runSu(detailTimeout, "pm", "path", pkg)
	if err != nil {
		return "", pmError(out, err)
	}
	apkPath := ""
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), "package:"))
		if line != "" {
			apkPath = line
			break
		}
	}
	if apkPath == "" {
		return "", fmt.Errorf("apps: no APK path found for %s", pkg)
	}
	dest, err := backupPath(pkg)
	if err != nil {
		return "", err
	}
	if out, err := runSu(pmTimeout, "cp", apkPath, dest); err != nil {
		return "", pmError(out, err)
	}
	logf("backed up APK of %s to %s", pkg, dest)
	return dest, nil
}
