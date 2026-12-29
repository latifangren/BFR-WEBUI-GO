package hotspot

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestShellSingleQuote(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"plain", "/data/misc/apexdata/SoftAp.xml", "'/data/misc/apexdata/SoftAp.xml'"},
		{"with spaces", "/tmp/my dir/file.xml", "'/tmp/my dir/file.xml'"},
		{"with single quote", "/tmp/a'b.xml", `'/tmp/a'"'"'b.xml'`},
		{"with double quote and specials", `/tmp/"a&b\c|d".xml`, `'/tmp/"a&b\c|d".xml'`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := shellSingleQuote(tt.in); got != tt.want {
				t.Errorf("shellSingleQuote(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestEscapeSedReplacement(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"plain", "MyHotspot123", "MyHotspot123"},
		{"backslash", `a\b`, `a\\b`},
		{"ampersand", `a&b`, `a\&b`},
		{"pipe", `a|b`, `a\|b`},
		{"single quote", `a'b`, `a'\''b`},
		{"double quote", `a"b`, `a"b`},
		{"all combined", `a\b&c|d'e"f`, `a\\b\&c\|d'\''e"f`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := escapeSedReplacement(tt.in); got != tt.want {
				t.Errorf("escapeSedReplacement(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestEscapeSedReplacement_WithSed(t *testing.T) {
	if _, err := exec.LookPath("sed"); err != nil {
		t.Skip("sed binary not available")
	}
	if _, err := exec.LookPath("sh"); err != nil {
		t.Skip("sh binary not available")
	}

	cases := []string{
		`plainPass123`,
		`has&ampersand`,
		`has\backslash`,
		`has|pipe`,
		`has'singlequote`,
		`has"doublequote`,
		`combo\&|'"end`,
	}

	for _, pass := range cases {
		t.Run(pass, func(t *testing.T) {
			dir := t.TempDir()
			xmlPath := filepath.Join(dir, "it's a softap.xml")
			orig := `<string name="Passphrase">OLD_PASS</string>` + "\n"
			if err := os.WriteFile(xmlPath, []byte(orig), 0o600); err != nil {
				t.Fatalf("write temp xml: %v", err)
			}

			cleanPass := escapeSedReplacement(pass)
			cmdStr := fmt.Sprintf("sed -i 's|<string name=\"Passphrase\">.*</string>|<string name=\"Passphrase\">%s</string>|' %s", cleanPass, shellSingleQuote(xmlPath))
			out, err := exec.Command("sh", "-c", cmdStr).CombinedOutput()
			if err != nil {
				t.Fatalf("sed failed for %q: %v (output: %s)\ncmd: %s", pass, err, string(out), cmdStr)
			}

			gotBytes, err := os.ReadFile(xmlPath)
			if err != nil {
				t.Fatalf("read temp xml: %v", err)
			}
			want := fmt.Sprintf(`<string name="Passphrase">%s</string>`+"\n", pass)
			if string(gotBytes) != want {
				t.Errorf("sed result mismatch for %q:\n got: %q\nwant: %q\ncmd: %s", pass, string(gotBytes), want, cmdStr)
			}
		})
	}
}
