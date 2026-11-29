package apps

// Protected packages: never uninstallable / disableable / clearable through
// the App Manager. Removing any of these can brick the WebUI itself, the
// root manager, or the device's launcher / system UI.
//
// The list is intentionally small and explicit. Additions are a code change
// on purpose — a config typo must never be able to unprotect the launcher.

var protectedPackages = map[string]bool{
	// BFR itself (package name of this WebUI when installed as an app is
	// not fixed; the Magisk module has no package, but guard the common
	// self-hosted name anyway) and the root managers.
	"com.topjohnwu.magisk": true, // Magisk Manager
	"me.weishu.kernelsu":   true, // KernelSU Manager
	"me.bmax.apatch":       true, // APatch Manager
	"com.sukisu.ultra":     true, // SukiSU Manager

	// Android core: launcher, settings, system UI, telephony.
	"com.android.settings":                  true,
	"com.android.systemui":                  true,
	"com.android.phone":                     true,
	"com.android.launcher":                  true,
	"com.android.launcher3":                 true,
	"com.google.android.apps.nexuslauncher": true, // Pixel Launcher
	"android":                               true,
	"com.android.shell":                     true,
	"com.android.inputmethod.latin":         true, // AOSP keyboard (only protected as fallback; see IsProtected)
}

// IsProtected reports whether pkg must never be uninstalled, disabled,
// or have its data cleared through this feature.
func IsProtected(pkg string) bool {
	return protectedPackages[pkg]
}

// IsSystemApp reports whether pkg is a system package, via
// `pm list packages -s <pkg>`. It re-queries pm (cheap, one package)
// instead of trusting a stale list snapshot.
func IsSystemApp(pkg string) (bool, error) {
	if !ValidPackageName(pkg) {
		return false, errInvalidPackage
	}
	out, err := runSu(listTimeout, "pm", "list", "packages", "-s", pkg)
	if err != nil && len(out) == 0 {
		return false, err
	}
	return parsePackageList(string(out))[pkg], nil
}
