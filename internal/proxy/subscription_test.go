package proxy

import "testing"

func TestSubscriptionURLValidation(t *testing.T) {
	for _, raw := range []string{"http://example.com/config.yaml", "https://127.0.0.1/config.yaml", "https://10.0.0.1/config.yaml", "https://user:pass@example.com/config.yaml", "https://router.local/config.yaml"} {
		if err := validateSubscriptionURL(raw); err == nil {
			t.Errorf("expected %q to be rejected", raw)
		}
	}
}
