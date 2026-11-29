package apps

import (
	"strings"
	"testing"
)

func TestValidPackageName(t *testing.T) {
	valid := []string{"com.example.app", "com.bitrvmp.bitv", "org.telegram.messenger"}
	for _, p := range valid {
		if !ValidPackageName(p) {
			t.Errorf("expected %q to be valid", p)
		}
	}
	invalid := []string{
		"", "com.example.app; rm -rf /", "com.example.app`id`", "com.example.app$(id)",
		"com.example.app' OR '1'='1", "-com.example", "com..example", "com.example/app",
		"com.example.app\npm uninstall android",
	}
	for _, p := range invalid {
		if ValidPackageName(p) {
			t.Errorf("expected %q to be invalid", p)
		}
	}
}

func TestShellQuote(t *testing.T) {
	if got := shellQuote("com.example.app"); got != "'com.example.app'" {
		t.Errorf("shellQuote = %q", got)
	}
	if got := shellQuote("a'b"); got != `'a'"'"'b'` {
		t.Errorf("shellQuote with quote = %q", got)
	}
}

func TestParsePackageListF(t *testing.T) {
	out := "package:/data/app/~~abc123/base.apk=com.example.app\n" +
		"package:/system/app/Settings/Settings.apk=com.android.settings\n" +
		"package:/data/app/com.bitrvmp.bitv-xyz/base.apk=com.bitrvmp.bitv\n"
	m := parsePackageListF(out)
	if len(m) != 3 {
		t.Fatalf("expected 3 entries, got %d: %v", len(m), m)
	}
	if m["com.example.app"] != "/data/app/~~abc123/base.apk" {
		t.Errorf("apk path = %q", m["com.example.app"])
	}
}

func TestBuildAppList(t *testing.T) {
	all := "package:/data/app/~~a/base.apk=com.example.app\n" +
		"package:/system/app/Settings/Settings.apk=com.android.settings\n"
	user := "package:com.example.app\n"
	disabled := "package:com.android.settings\n"
	apps := buildAppList(all, user, disabled)
	if len(apps) != 2 {
		t.Fatalf("expected 2 apps, got %d", len(apps))
	}
	// User app first.
	if apps[0].PackageName != "com.example.app" || apps[0].IsSystem {
		t.Errorf("first app = %+v, want user app com.example.app", apps[0])
	}
	if !apps[1].IsSystem || apps[1].IsEnabled {
		t.Errorf("second app = %+v, want disabled system app", apps[1])
	}
	if !apps[1].IsProtected {
		t.Errorf("com.android.settings should be protected")
	}
}

func TestParseDumpsysPackage(t *testing.T) {
	out := `Packages:
  Package [com.example.app] (12345):
    userId=10123
    pkg=Package{abc com.example.app}
    codePath=/data/app/~~a/com.example.app-xyz/base.apk
    resourcePath=/data/app/~~a/com.example.app-xyz/base.apk
    dataPath=/data/user/0/com.example.app
    versionCode=123 targetSdk=34
    versionName=1.2.3
    installerPackageName=com.android.vending
    primaryCpuAbi=arm64-v8a
    firstInstallTime=2026-01-02T03:04:05Z
    lastUpdateTime=2026-11-20T10:00:00Z
    grantedPermissions:
      android.permission.INTERNET: granted=true
      android.permission.ACCESS_NETWORK_STATE: granted=true
`
	d := &AppDetail{}
	parseDumpsysPackage(out, d)
	if d.VersionName != "1.2.3" {
		t.Errorf("versionName = %q", d.VersionName)
	}
	if d.VersionCode != 123 {
		t.Errorf("versionCode = %d", d.VersionCode)
	}
	if d.Installer != "com.android.vending" {
		t.Errorf("installer = %q", d.Installer)
	}
	if d.DataDir != "/data/user/0/com.example.app" {
		t.Errorf("dataDir = %q", d.DataDir)
	}
	if d.PrimaryABI != "arm64-v8a" {
		t.Errorf("primaryAbi = %q", d.PrimaryABI)
	}
	if len(d.Permissions) != 2 || d.Permissions[0] != "android.permission.INTERNET" {
		t.Errorf("permissions = %v", d.Permissions)
	}
}

func TestParsePackageUIDs(t *testing.T) {
	out := "package:com.example.app uid:10123\npackage:com.android.settings uid:1000\n"
	m := parsePackageUIDs(out)
	if m[10123] != "com.example.app" || m[1000] != "com.android.settings" {
		t.Errorf("uid map = %v", m)
	}
}

func TestIsProtected(t *testing.T) {
	for _, p := range []string{"com.android.settings", "com.android.systemui", "com.topjohnwu.magisk"} {
		if !IsProtected(p) {
			t.Errorf("expected %s to be protected", p)
		}
	}
	if IsProtected("com.example.app") {
		t.Error("user app must not be protected")
	}
}

func TestValidateAPKFileRejectsSplitBundles(t *testing.T) {
	if err := ValidateAPKFile("/tmp/app.apks"); err == nil || !strings.Contains(err.Error(), "Fase 2") {
		t.Errorf("expected Fase 2 rejection for .apks, got %v", err)
	}
	if err := ValidateAPKFile("/tmp/app.xapk"); err == nil {
		t.Error("expected rejection for .xapk")
	}
}
