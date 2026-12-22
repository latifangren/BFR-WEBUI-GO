package proxy_test

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"bfr-webui-go/internal/proxy"
)

func TestCoreCapabilityMatrix(t *testing.T) {
	cases := []struct {
		core    string
		xclash  string
		mode    string
		want    proxy.ModeSupportLevel
		wantErr bool
	}{
		{"mihomo", "mihomo", "tproxy", proxy.SupportConfigDependent, false},
		{"clash", "mihomo", "tun", proxy.SupportConfigDependent, false},
		{"sing-box", "", "mixed", proxy.SupportConfigDependent, false},
		{"xray", "", "tproxy", proxy.SupportSupported, false},
		{"xray", "", "redirect", proxy.SupportUnsupported, true},
		{"xray", "", "tun", proxy.SupportUnsupported, true},
		{"v2fly", "", "tproxy", proxy.SupportSupported, false},
		{"v2fly", "", "enhance", proxy.SupportUnsupported, true},
		{"hysteria", "", "redirect", proxy.SupportSupported, false},
		{"hysteria", "", "tproxy", proxy.SupportSupported, false},
		{"hysteria", "", "enhance", proxy.SupportSupported, false},
		{"hysteria", "", "tun", proxy.SupportUnsupported, true},
		{"hysteria", "", "mixed", proxy.SupportUnsupported, true},
	}

	for _, tc := range cases {
		got, _, err := proxy.ValidateCoreNetworkMode(tc.core, tc.xclash, tc.mode)
		if tc.wantErr && err == nil {
			t.Errorf("ValidateCoreNetworkMode(%q, %q, %q) expected error, got nil", tc.core, tc.xclash, tc.mode)
		}
		if !tc.wantErr && err != nil {
			t.Errorf("ValidateCoreNetworkMode(%q, %q, %q) unexpected error: %v", tc.core, tc.xclash, tc.mode, err)
		}
		if got != tc.want {
			t.Errorf("ValidateCoreNetworkMode(%q, %q, %q) = %s, want %s", tc.core, tc.xclash, tc.mode, got, tc.want)
		}
	}
}

func TestSaveBoxSettingsRejectsIncompatibleMode(t *testing.T) {
	tempDir := t.TempDir()
	t.Setenv("BFR_BOX_BASE", tempDir)

	err := proxy.SaveBoxSettings(proxy.BoxSettings{
		BinName:     "xray",
		NetworkMode: "tun",
	})
	if err == nil {
		t.Fatalf("expected error saving xray with tun mode, got nil")
	}

	if err := proxy.SaveBoxSettings(proxy.BoxSettings{
		BinName:     "xray",
		NetworkMode: "tproxy",
	}); err != nil {
		t.Fatalf("expected xray + tproxy to succeed, got: %v", err)
	}
}

func TestResolveCoreAssetURLAllCores(t *testing.T) {
	tests := []struct {
		coreID     string
		version    string
		abi        string
		wantSuffix string
	}{
		{"mihomo", "v1.19.0", "arm64", "/v1.19.0/mihomo-android-arm64-v8-v1.19.0.gz"},
		{"sing-box", "v1.11.4", "arm64", "/v1.11.4/sing-box-1.11.4-android-arm64.tar.gz"},
		{"xray", "v25.1.30", "arm64", "/v25.1.30/Xray-android-arm64-v8a.zip"},
		{"v2fly", "v5.28.0", "arm64", "/v5.28.0/v2ray-android-arm64-v8a.zip"},
		{"hysteria", "v2.6.1", "arm64", "/app%2Fv2.6.1/hysteria-android-arm64"},
	}

	for _, tc := range tests {
		spec, ok := proxy.LookupCoreSpec(tc.coreID, "")
		if !ok {
			t.Fatalf("LookupCoreSpec(%q) not found", tc.coreID)
		}
		gotURL, _, err := proxy.ResolveCoreAssetURL(spec, tc.version, tc.abi)
		if err != nil {
			t.Fatalf("ResolveCoreAssetURL(%s) error: %v", tc.coreID, err)
		}
		if !strings.HasSuffix(gotURL, tc.wantSuffix) {
			t.Errorf("ResolveCoreAssetURL(%s) = %q, want suffix %q", tc.coreID, gotURL, tc.wantSuffix)
		}
	}

	legacyClash, ok := proxy.LookupCoreSpec("clash", "premium")
	if !ok {
		t.Fatalf("expected legacy clash spec")
	}
	if _, _, err := proxy.ResolveCoreAssetURL(legacyClash, "v1.0.0", "arm64"); err == nil {
		t.Errorf("expected legacy clash download resolution to fail because upstream repo is deleted")
	}
}

func TestFetchLatestCoreVersionFallsBackOnAPIRateLimit(t *testing.T) {
	spec, ok := proxy.LookupCoreSpec("mihomo", "")
	if !ok {
		t.Fatal("expected Mihomo core spec")
	}
	client := &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		resp := &http.Response{Header: make(http.Header), Body: io.NopCloser(strings.NewReader("")), Request: req}
		switch {
		case strings.EqualFold(req.URL.Hostname(), "api.github.com"):
			resp.StatusCode = http.StatusForbidden
			resp.Body = io.NopCloser(strings.NewReader(`{"message":"API rate limit exceeded"}`))
			return resp, nil
		case strings.EqualFold(req.URL.Hostname(), "github.com") && req.URL.Path == "/MetaCubeX/mihomo/releases/latest":
			resp.StatusCode = http.StatusFound
			resp.Header.Set("Location", "https://github.com/MetaCubeX/mihomo/releases/tag/v1.19.34")
			return resp, nil
		default:
			return nil, fmt.Errorf("unexpected URL: %s", req.URL)
		}
	})}
	restoreClient := proxy.SetCoreHTTPClientForTest(client)
	defer restoreClient()

	version, err := proxy.FetchLatestCoreVersion(context.Background(), spec)
	if err != nil {
		t.Fatalf("FetchLatestCoreVersion failed with API rate-limit fallback: %v", err)
	}
	if version != "v1.19.34" {
		t.Fatalf("expected fallback version v1.19.34, got %q", version)
	}
}

func TestFetchLatestHysteriaVersionHandlesNestedTagAndRepoRename(t *testing.T) {
	spec, ok := proxy.LookupCoreSpec("hysteria", "")
	if !ok {
		t.Fatal("expected Hysteria core spec")
	}
	// Verify GitHub's repository-owner redirect is followed before resolving Hysteria's app/v* tag.
	client := &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		resp := &http.Response{Header: make(http.Header), Body: io.NopCloser(strings.NewReader("")), Request: req}
		switch {
		case strings.EqualFold(req.URL.Hostname(), "api.github.com"):
			resp.StatusCode = http.StatusForbidden
			resp.Body = io.NopCloser(strings.NewReader(`{"message":"API rate limit exceeded"}`))
			return resp, nil
		case strings.EqualFold(req.URL.Hostname(), "github.com") && req.URL.Path == "/apernet/hysteria/releases/latest":
			resp.StatusCode = http.StatusFound
			resp.Header.Set("Location", "https://github.com/HyNetworks/hysteria/releases/latest")
			return resp, nil
		case strings.EqualFold(req.URL.Hostname(), "github.com") && req.URL.Path == "/HyNetworks/hysteria/releases/latest":
			resp.StatusCode = http.StatusFound
			resp.Header.Set("Location", "https://github.com/apernet/hysteria/releases/tag/app/v2.14.0")
			return resp, nil
		default:
			return nil, fmt.Errorf("unexpected URL: %s", req.URL)
		}
	})}
	restoreClient := proxy.SetCoreHTTPClientForTest(client)
	defer restoreClient()

	version, err := proxy.FetchLatestCoreVersion(context.Background(), spec)
	if err != nil {
		t.Fatalf("FetchLatestCoreVersion failed with Hysteria's nested release tag: %v", err)
	}
	if version != "v2.14.0" {
		t.Fatalf("expected normalized Hysteria version v2.14.0, got %q", version)
	}
}

func TestInstallCoreSyncAndLifecycle(t *testing.T) {
	tempDir := t.TempDir()
	t.Setenv("BFR_BOX_BASE", tempDir)
	t.Setenv("BFR_PROXY_ARCH", "arm64")

	fakeELF := append([]byte{0x7f, 'E', 'L', 'F'}, []byte("fake-arm64-proxy-core-binary-payload")...)

	mux := http.NewServeMux()
	mux.HandleFunc("/repos/MetaCubeX/mihomo/releases/latest", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]string{"tag_name": "v1.19.2"})
	})
	mux.HandleFunc("/download/mihomo/v1.19.2/mihomo-android-arm64-v8-v1.19.2.gz", func(w http.ResponseWriter, r *http.Request) {
		var buf bytes.Buffer
		gz := gzip.NewWriter(&buf)
		_, _ = gz.Write(fakeELF)
		_ = gz.Close()
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(buf.Bytes())
	})
	mux.HandleFunc("/download/sing-box/v1.11.4/sing-box-1.11.4-android-arm64.tar.gz", func(w http.ResponseWriter, r *http.Request) {
		var buf bytes.Buffer
		gz := gzip.NewWriter(&buf)
		tw := tar.NewWriter(gz)
		hdr := &tar.Header{
			Name: "sing-box-1.11.4-android-arm64/sing-box",
			Mode: 0755,
			Size: int64(len(fakeELF)),
		}
		_ = tw.WriteHeader(hdr)
		_, _ = tw.Write(fakeELF)
		_ = tw.Close()
		_ = gz.Close()
		_, _ = w.Write(buf.Bytes())
	})
	mux.HandleFunc("/download/xray/v25.1.30/Xray-android-arm64-v8a.zip", func(w http.ResponseWriter, r *http.Request) {
		var buf bytes.Buffer
		zw := zip.NewWriter(&buf)
		fw, _ := zw.Create("xray")
		_, _ = fw.Write(fakeELF)
		_ = zw.Close()
		_, _ = w.Write(buf.Bytes())
	})
	mux.HandleFunc("/download/hysteria/app/v2.6.1/hysteria-android-arm64", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(fakeELF)
	})

	srv := httptest.NewServer(mux)
	defer srv.Close()

	// Route allowlisted GitHub URLs to our local test server via custom RoundTripper.
	client := &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			cloned := req.Clone(req.Context())
			switch {
			case strings.Contains(req.URL.Host, "api.github.com"):
				cloned.URL.Scheme = "http"
				cloned.URL.Host = strings.TrimPrefix(srv.URL, "http://")
			case strings.Contains(req.URL.Host, "github.com"):
				cloned.URL.Scheme = "http"
				cloned.URL.Host = strings.TrimPrefix(srv.URL, "http://")
				switch {
				case strings.Contains(req.URL.Path, "MetaCubeX/mihomo/releases/download"):
					cloned.URL.Path = strings.Replace(req.URL.Path, "/MetaCubeX/mihomo/releases/download", "/download/mihomo", 1)
				case strings.Contains(req.URL.Path, "SagerNet/sing-box/releases/download"):
					cloned.URL.Path = strings.Replace(req.URL.Path, "/SagerNet/sing-box/releases/download", "/download/sing-box", 1)
				case strings.Contains(req.URL.Path, "XTLS/Xray-core/releases/download"):
					cloned.URL.Path = strings.Replace(req.URL.Path, "/XTLS/Xray-core/releases/download", "/download/xray", 1)
				case strings.Contains(req.URL.Path, "apernet/hysteria/releases/download"):
					cloned.URL.Path = strings.Replace(req.URL.Path, "/apernet/hysteria/releases/download", "/download/hysteria", 1)
				}
			}
			return http.DefaultTransport.RoundTrip(cloned)
		}),
	}
	restoreClient := proxy.SetCoreHTTPClientForTest(client)
	defer restoreClient()

	// 1. Install Mihomo via "latest" tag lookup (gzip)
	rec, err := proxy.InstallCoreSync(context.Background(), proxy.CoreMihomo, "latest", nil)
	if err != nil {
		t.Fatalf("InstallCoreSync(mihomo) failed: %v", err)
	}
	if rec.Version != "v1.19.2" {
		t.Errorf("expected version v1.19.2, got %s", rec.Version)
	}
	mihomoPath := filepath.Join(tempDir, "bin", "xclash", "mihomo")
	if _, err := os.Stat(mihomoPath); err != nil {
		t.Fatalf("expected installed mihomo binary at %s: %v", mihomoPath, err)
	}

	// 2. Install sing-box (tar.gz)
	if _, err := proxy.InstallCoreSync(context.Background(), proxy.CoreSingBox, "v1.11.4", nil); err != nil {
		t.Fatalf("InstallCoreSync(sing-box) failed: %v", err)
	}

	// 3. Install xray (zip)
	if _, err := proxy.InstallCoreSync(context.Background(), proxy.CoreXray, "v25.1.30", nil); err != nil {
		t.Fatalf("InstallCoreSync(xray) failed: %v", err)
	}

	// 4. Install hysteria (raw binary)
	if _, err := proxy.InstallCoreSync(context.Background(), proxy.CoreHysteria, "v2.6.1", nil); err != nil {
		t.Fatalf("InstallCoreSync(hysteria) failed: %v", err)
	}

	// 5. Re-install mihomo to verify backup creation and rollback
	if _, err := proxy.InstallCoreSync(context.Background(), proxy.CoreMihomo, "v1.19.2", nil); err != nil {
		t.Fatalf("second InstallCoreSync(mihomo) failed: %v", err)
	}
	if err := proxy.RestoreCoreBackup("mihomo"); err != nil {
		t.Fatalf("RestoreCoreBackup(mihomo) failed: %v", err)
	}

	// 6. Uninstall sing-box and verify removal
	if err := proxy.UninstallCore("sing-box"); err != nil {
		t.Fatalf("UninstallCore(sing-box) failed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(tempDir, "bin", "sing-box")); !os.IsNotExist(err) {
		t.Errorf("expected sing-box binary to be removed")
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}
