package proxy

import "testing"

func TestSubscriptionURLValidation(t *testing.T) {
	for _, raw := range []string{"http://example.com/config.yaml", "https://127.0.0.1/config.yaml", "https://10.0.0.1/config.yaml", "https://user:pass@example.com/config.yaml", "https://router.local/config.yaml"} {
		if err := validateSubscriptionURL(raw); err == nil {
			t.Errorf("expected %q to be rejected", raw)
		}
	}
}

func TestTailLogShellCommandQuoting(t *testing.T) {
	tests := []struct {
		name    string
		logFile string
		want    string
	}{
		{
			name:    "simple path",
			logFile: "/data/adb/box/run/runs.log",
			want:    "tail -n 50 -f /data/adb/box/run/runs.log",
		},
		{
			name:    "path with spaces",
			logFile: "/tmp/my dir/runs.log",
			want:    "tail -n 50 -f '/tmp/my dir/runs.log'",
		},
		{
			name:    "path with single quote and shell metacharacters",
			logFile: "/tmp/a'b;id$(echo x).log",
			want:    `tail -n 50 -f '/tmp/a'\''b;id$(echo x).log'`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tailLogShellCommand(tt.logFile); got != tt.want {
				t.Errorf("tailLogShellCommand(%q) = %q, want %q", tt.logFile, got, tt.want)
			}
		})
	}
}
