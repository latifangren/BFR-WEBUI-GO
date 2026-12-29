package scrcpy

import (
	"reflect"
	"strings"
	"testing"
)

func TestIsPrintableASCII(t *testing.T) {
	if !isPrintableASCII("hello world! 123 ~") {
		t.Error("plain ASCII should be printable")
	}
	for _, s := range []string{"á", "tiếng Việt", "你好", "😀", "tab\there", "new\nline"} {
		if isPrintableASCII(s) {
			t.Errorf("%q should not be printable ASCII", s)
		}
	}
}

func TestInputTextCommands(t *testing.T) {
	cases := []struct {
		in   string
		want []string
	}{
		{"hello", []string{"input text 'hello'"}},
		{"hello world", []string{"input text 'hello%sworld'"}},
		{"it's", []string{`input text 'it'\''s'`}},
		{"a & b; rm -rf /", []string{"input text 'a%s&%sb;%srm%s-rf%s/'"}},
		// Literal "%s" must not be turned into a space by the input command.
		{"100%sure", []string{"input text '100%'", "input text 'sure'"}},
		{"%", []string{"input text '%'"}},
	}
	for _, c := range cases {
		if got := inputTextCommands(c.in); !reflect.DeepEqual(got, c.want) {
			t.Errorf("inputTextCommands(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

// The helper claims com.android.shell to ClipboardService, so it must run
// as UID 2000 (shell); as root Android rejects the claim and the
// clipboard-paste fallback dies.
func TestTextInjectCommandsRunAsShellUID(t *testing.T) {
	setup, copyCmd, run := textInjectCommands("/data/adb/modules/bfr_webui_go/bin/text_inject.dex", "dGnhur8=")
	for _, want := range []string{"mkdir -p", "dalvik-cache/arm64", "chown -R 2000:2000"} {
		if !strings.Contains(setup, want) {
			t.Errorf("setup %q missing %q", setup, want)
		}
	}
	for _, want := range []string{"cp -f", "chown 2000:2000", "chmod 444", "/data/local/tmp/textinjecttmp/text_inject.dex"} {
		if !strings.Contains(copyCmd, want) {
			t.Errorf("copy %q missing %q", copyCmd, want)
		}
	}
	for _, want := range []string{"su 2000 -c", "ANDROID_DATA=/data/local/tmp/textinjecttmp", "CLASSPATH=/data/local/tmp/textinjecttmp/text_inject.dex", "app_process / org.bfr.textinject.TextInject dGnhur8="} {
		if !strings.Contains(run, want) {
			t.Errorf("run %q missing %q", run, want)
		}
	}
	if strings.HasPrefix(run, "CLASSPATH=") {
		t.Errorf("run %q launches app_process directly as root", run)
	}
}
