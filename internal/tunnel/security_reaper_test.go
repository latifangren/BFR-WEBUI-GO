package tunnel

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestValidateTailscaleAuthKey(t *testing.T) {
	valid := []string{
		"",
		"tskey-auth-k12345CNTRL-abcdef012345",
		"ts_key.123-abc",
		"AbC09._-",
	}
	for _, key := range valid {
		if err := validateTailscaleAuthKey(key); err != nil {
			t.Errorf("expected tailscale key %q to be valid, got error: %v", key, err)
		}
	}

	invalid := []string{
		"; id",
		"$(whoami)",
		"`id`",
		"tskey'evil",
		"tskey with space",
		"tskey\nwhoami",
		"tskey\rwhoami",
		"tskey|cat",
		"tskey&id",
		"tskey\tfoo",
	}
	for _, key := range invalid {
		if err := validateTailscaleAuthKey(key); err == nil {
			t.Errorf("expected tailscale key %q to be rejected, got nil", key)
		}
	}
}

func TestValidateZeroTierNetworkID(t *testing.T) {
	valid := []string{
		"0123456789abcdef",
		"ABCDEF0123456789",
		"a1b2c3d4e5f60718",
	}
	for _, id := range valid {
		if err := validateZeroTierNetworkID(id); err != nil {
			t.Errorf("expected zerotier network ID %q to be valid, got error: %v", id, err)
		}
	}

	invalid := []string{
		"",
		"n12345",
		"0123456789abcde",   // 15 chars
		"0123456789abcdef0", // 17 chars
		"0123456789abcdeg",  // non-hex
		"0123456789abcdef;id",
		"$(id)",
		"`id`",
		"0123456789abcd'f",
		"0123456789abcdef\n",
		"01234567 89abcdef",
	}
	for _, id := range invalid {
		if err := validateZeroTierNetworkID(id); err == nil {
			t.Errorf("expected zerotier network ID %q to be rejected, got nil", id)
		}
	}
}

func TestShellSingleQuote(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"/usr/bin/tailscale", "'/usr/bin/tailscale'"},
		{"/data/my bin/tailscale", "'/data/my bin/tailscale'"},
		{"/data/a'b/tailscale", `'/data/a'"'"'b/tailscale'`},
		{"; id; echo '", `'; id; echo '"'"''`},
	}
	for _, tc := range cases {
		if got := shellSingleQuote(tc.in); got != tc.want {
			t.Errorf("shellSingleQuote(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestStartTunnelRejectsInvalidInputsBeforeExec(t *testing.T) {
	tempDir := t.TempDir()
	t.Setenv("BFR_DATA_DIR", tempDir)

	marker := filepath.Join(tempDir, "executed")
	script := "#!/bin/sh\necho executed > '" + marker + "'\n"

	if _, err := DownloadBinary("tailscale", bytes.NewReader([]byte(script)), "tailscale"); err != nil {
		t.Fatalf("failed installing mock tailscale: %v", err)
	}
	if _, err := DownloadBinary("zerotier", bytes.NewReader([]byte(script)), "zerotier-cli"); err != nil {
		t.Fatalf("failed installing mock zerotier: %v", err)
	}

	m := newManager()

	if err := m.StartTunnel(TunnelConfig{
		Engine:           "tailscale",
		Enabled:          true,
		TailscaleAuthKey: "tskey; touch " + marker,
	}); err == nil || !strings.Contains(err.Error(), "tailscale_auth_key") {
		t.Fatalf("expected invalid tailscale_auth_key error, got: %v", err)
	}

	if err := m.StartTunnel(TunnelConfig{
		Engine:            "zerotier",
		Enabled:           true,
		ZeroTierNetworkID: "0123456789abcdef; id",
	}); err == nil || !strings.Contains(err.Error(), "zerotier_network_id") {
		t.Fatalf("expected invalid zerotier_network_id error, got: %v", err)
	}

	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Fatalf("expected mock binary not to be executed, stat err=%v", err)
	}
}

func TestReaperNaturalExitClearsState(t *testing.T) {
	t.Setenv("BFR_DATA_DIR", t.TempDir())
	m := newManager()

	ctx, cancel := context.WithCancel(context.Background())
	cmd := exec.CommandContext(ctx, "sh", "-c", "echo https://abc-123.trycloudflare.com; sleep 0.05")

	m.mu.Lock()
	m.activeEngine = "cloudflare"
	err := m.launchProcess(cmd, cancel, reURL, "Cloudflare", "Started test process")
	done := m.cmdDone
	m.mu.Unlock()
	if err != nil {
		cancel()
		t.Fatalf("launchProcess failed: %v", err)
	}

	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatalf("timed out waiting for process reaper after natural exit")
	}

	if cmd.ProcessState == nil {
		t.Fatalf("expected cmd.ProcessState to be populated after reaper ran cmd.Wait()")
	}

	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.active || m.cmd != nil || m.cmdCancel != nil || m.cmdDone != nil || m.publicURL != "" || m.activeEngine != "" {
		t.Fatalf("expected state cleared after natural exit, got active=%v cmd=%v cancel=%v done=%v url=%q engine=%q",
			m.active, m.cmd, m.cmdCancel, m.cmdDone, m.publicURL, m.activeEngine)
	}
}

func TestReaperStopKillsAndReapsCleanly(t *testing.T) {
	t.Setenv("BFR_DATA_DIR", t.TempDir())
	m := newManager()

	ctx, cancel := context.WithCancel(context.Background())
	cmd := exec.CommandContext(ctx, "sh", "-c", "exec sleep 5")

	m.mu.Lock()
	m.activeEngine = "cloudflare"
	err := m.launchProcess(cmd, cancel, reURL, "Cloudflare", "Started long process")
	done := m.cmdDone
	m.mu.Unlock()
	if err != nil {
		cancel()
		t.Fatalf("launchProcess failed: %v", err)
	}

	if err := m.StopTunnel(); err != nil {
		t.Fatalf("StopTunnel failed: %v", err)
	}

	select {
	case <-done:
	default:
		t.Fatalf("expected StopTunnel to wait for reaper done channel to close")
	}

	if cmd.ProcessState == nil {
		t.Fatalf("expected cmd.ProcessState to be populated after StopTunnel")
	}

	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.active || m.cmd != nil || m.cmdCancel != nil || m.cmdDone != nil || m.activeEngine != "" {
		t.Fatalf("expected cleared state after StopTunnel, got active=%v cmd=%v engine=%q", m.active, m.cmd, m.activeEngine)
	}
}

func TestReaperStaleGenerationDoesNotClearNewerSession(t *testing.T) {
	t.Setenv("BFR_DATA_DIR", t.TempDir())
	m := newManager()

	ctx1, cancel1 := context.WithCancel(context.Background())
	cmd1 := exec.CommandContext(ctx1, "sh", "-c", "sleep 0.1")

	m.mu.Lock()
	m.activeEngine = "cloudflare"
	if err := m.launchProcess(cmd1, cancel1, reURL, "Cloudflare", "Started gen1"); err != nil {
		m.mu.Unlock()
		cancel1()
		t.Fatalf("launchProcess gen1 failed: %v", err)
	}
	done1 := m.cmdDone

	ctx2, cancel2 := context.WithCancel(context.Background())
	cmd2 := exec.CommandContext(ctx2, "sh", "-c", "exec sleep 5")
	m.activeEngine = "ngrok"
	if err := m.launchProcess(cmd2, cancel2, reNgrokURL, "Ngrok", "Started gen2"); err != nil {
		m.mu.Unlock()
		cancel2()
		t.Fatalf("launchProcess gen2 failed: %v", err)
	}
	gen2 := m.gen
	done2 := m.cmdDone
	m.mu.Unlock()

	select {
	case <-done1:
	case <-time.After(3 * time.Second):
		t.Fatalf("timed out waiting for gen1 reaper")
	}

	m.mu.RLock()
	stillActive := m.active
	stillCmd := m.cmd
	stillGen := m.gen
	stillEngine := m.activeEngine
	m.mu.RUnlock()

	if !stillActive || stillCmd != cmd2 || stillGen != gen2 || stillEngine != "ngrok" {
		t.Fatalf("stale gen1 reaper corrupted gen2 state: active=%v cmdMatch=%v gen=%d(want %d) engine=%q",
			stillActive, stillCmd == cmd2, stillGen, gen2, stillEngine)
	}

	if err := m.StopTunnel(); err != nil {
		t.Fatalf("StopTunnel gen2 failed: %v", err)
	}
	select {
	case <-done2:
	default:
		t.Fatalf("expected gen2 reaper done channel to be closed after StopTunnel")
	}
}

func TestReaperKillsGrandchildProcessGroup(t *testing.T) {
	t.Setenv("BFR_DATA_DIR", t.TempDir())
	m := newManager()

	ctx, cancel := context.WithCancel(context.Background())
	// Spawn a background grandchild inheriting stdout/stderr; without Setpgid +
	// process-group kill, outputWG.Wait() would block until sleep exits.
	cmd := exec.CommandContext(ctx, "sh", "-c", "sleep 30 & wait")

	m.mu.Lock()
	m.activeEngine = "cloudflare"
	err := m.launchProcess(cmd, cancel, reURL, "Cloudflare", "Started parent+grandchild")
	done := m.cmdDone
	m.mu.Unlock()
	if err != nil {
		cancel()
		t.Fatalf("launchProcess failed: %v", err)
	}

	// Give sh a moment to fork the sleep grandchild.
	time.Sleep(100 * time.Millisecond)

	start := time.Now()
	if err := m.StopTunnel(); err != nil {
		t.Fatalf("StopTunnel failed: %v", err)
	}
	elapsed := time.Since(start)

	select {
	case <-done:
	default:
		t.Fatalf("expected StopTunnel to wait for reaper done channel to close")
	}
	if elapsed > 1500*time.Millisecond {
		t.Fatalf("StopTunnel took too long (%v); grandchild process group may have survived", elapsed)
	}
}
