package scrcpy

import (
	"reflect"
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
