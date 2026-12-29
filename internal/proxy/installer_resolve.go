package proxy

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// ResolveCoreAssetURL builds the official upstream asset URL and archive format for a core, version, and ABI.
// Equivalent to box.tool:upkernel asset resolution, implemented in native Go.
func ResolveCoreAssetURL(spec CoreSpec, version, abi string) (assetURL string, cleanVersion string, err error) {
	if !spec.Installable {
		msg := spec.InstallNotice
		if msg == "" {
			msg = fmt.Sprintf("core %s cannot be downloaded automatically", spec.ID)
		}
		return "", "", errors.New(msg)
	}

	cleanVersion = strings.TrimSpace(version)
	if cleanVersion == "" {
		return "", "", errors.New("empty release version")
	}

	normABI := normalizeABI(abi)
	if normABI == "" {
		return "", "", fmt.Errorf("unsupported architecture %q", abi)
	}

	switch spec.ID {
	case CoreMihomo:
		if !strings.HasPrefix(cleanVersion, "v") && !strings.HasPrefix(cleanVersion, "alpha-") {
			cleanVersion = "v" + cleanVersion
		}
		archLabel, platform := mihomoArchPlatform(normABI)
		filename := fmt.Sprintf("mihomo-%s-%s-%s.gz", platform, archLabel, cleanVersion)
		return fmt.Sprintf("%s/%s/%s", strings.TrimRight(spec.DownloadBase, "/"), url.PathEscape(cleanVersion), filename), cleanVersion, nil

	case CoreSingBox:
		if !strings.HasPrefix(cleanVersion, "v") {
			cleanVersion = "v" + cleanVersion
		}
		verNoV := strings.TrimPrefix(cleanVersion, "v")
		archLabel, platform := singBoxArchPlatform(normABI)
		filename := fmt.Sprintf("sing-box-%s-%s-%s.tar.gz", verNoV, platform, archLabel)
		return fmt.Sprintf("%s/%s/%s", strings.TrimRight(spec.DownloadBase, "/"), url.PathEscape(cleanVersion), filename), cleanVersion, nil

	case CoreXray, CoreV2fly:
		if !strings.HasPrefix(cleanVersion, "v") {
			cleanVersion = "v" + cleanVersion
		}
		binPrefix := "Xray"
		if spec.ID == CoreV2fly {
			binPrefix = "v2ray"
		}
		zipName, err := xrayV2flyArchiveName(binPrefix, normABI)
		if err != nil {
			return "", "", err
		}
		return fmt.Sprintf("%s/%s/%s", strings.TrimRight(spec.DownloadBase, "/"), url.PathEscape(cleanVersion), zipName), cleanVersion, nil

	case CoreHysteria:
		verNoV := strings.TrimPrefix(cleanVersion, "app/v")
		verNoV = strings.TrimPrefix(verNoV, "v")
		cleanVersion = "v" + verNoV
		archLabel, _ := singBoxArchPlatform(normABI)
		filename := fmt.Sprintf("hysteria-android-%s", archLabel)
		if normABI != "arm64" && normABI != "arm" {
			filename = fmt.Sprintf("hysteria-linux-%s", archLabel)
		}
		return fmt.Sprintf("%s/app%%2Fv%s/%s", strings.TrimRight(spec.DownloadBase, "/"), url.PathEscape(verNoV), filename), cleanVersion, nil

	default:
		return "", "", fmt.Errorf("unsupported core %q", spec.ID)
	}
}

func normalizeABI(abi string) string {
	switch strings.ToLower(strings.TrimSpace(abi)) {
	case "arm64", "aarch64", "arm64-v8a", "arm64-v8":
		return "arm64"
	case "arm", "armv7", "armv7l", "armv8l", "armeabi-v7a":
		return "arm"
	case "amd64", "x86_64":
		return "amd64"
	case "386", "i386", "i686", "x86":
		return "386"
	default:
		return ""
	}
}

func mihomoArchPlatform(normABI string) (arch string, platform string) {
	switch normABI {
	case "arm64":
		return "arm64-v8", "android"
	case "arm":
		return "armv7", "linux"
	case "amd64":
		return "amd64", "linux"
	case "386":
		return "386", "linux"
	default:
		return normABI, "linux"
	}
}

func singBoxArchPlatform(normABI string) (arch string, platform string) {
	switch normABI {
	case "arm64":
		return "arm64", "android"
	case "arm":
		return "armv7", "linux"
	case "amd64":
		return "amd64", "linux"
	case "386":
		return "386", "linux"
	default:
		return normABI, "linux"
	}
}

func xrayV2flyArchiveName(prefix, normABI string) (string, error) {
	switch normABI {
	case "arm64":
		return prefix + "-android-arm64-v8a.zip", nil
	case "arm":
		return prefix + "-linux-arm32-v7a.zip", nil
	case "amd64":
		return prefix + "-linux-64.zip", nil
	case "386":
		return prefix + "-linux-32.zip", nil
	default:
		return "", fmt.Errorf("unsupported ABI %q for %s", normABI, prefix)
	}
}

// FetchLatestCoreVersion queries the allowlisted GitHub release metadata endpoint for a core.
func FetchLatestCoreVersion(ctx context.Context, spec CoreSpec) (string, error) {
	if spec.ReleaseAPI == "" {
		return "", fmt.Errorf("no release API configured for %s", spec.ID)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, spec.ReleaseAPI, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "BFR-WebUI-Go")

	resp, err := coreHTTPClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to fetch release metadata: %w", err)
	}
	if resp.StatusCode == http.StatusForbidden {
		resp.Body.Close()
		if version, fallbackErr := fetchLatestReleaseTagFromPage(ctx, spec); fallbackErr == nil {
			return version, nil
		} else {
			return "", fmt.Errorf("release metadata returned HTTP 403 and GitHub release-page fallback failed: %w", fallbackErr)
		}
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		defer resp.Body.Close()
		return "", fmt.Errorf("release metadata returned HTTP %d", resp.StatusCode)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return "", err
	}

	var single struct {
		TagName string `json:"tag_name"`
	}
	if err := json.Unmarshal(body, &single); err == nil && strings.TrimSpace(single.TagName) != "" {
		return normalizeReleaseTag(spec.ID, single.TagName), nil
	}

	var list []struct {
		TagName string `json:"tag_name"`
	}
	if err := json.Unmarshal(body, &list); err == nil && len(list) > 0 && strings.TrimSpace(list[0].TagName) != "" {
		return normalizeReleaseTag(spec.ID, list[0].TagName), nil
	}

	return "", errors.New("could not parse tag_name from release metadata")
}

func fetchLatestReleaseTagFromPage(ctx context.Context, spec CoreSpec) (string, error) {
	apiURL, err := url.Parse(spec.ReleaseAPI)
	if err != nil || apiURL.Scheme != "https" || !strings.EqualFold(apiURL.Hostname(), "api.github.com") {
		return "", errors.New("release API is not an allowlisted GitHub endpoint")
	}
	apiParts := strings.Split(strings.Trim(apiURL.Path, "/"), "/")
	if len(apiParts) != 5 || apiParts[0] != "repos" || apiParts[3] != "releases" || apiParts[4] != "latest" {
		return "", errors.New("release API path is not a latest-release endpoint")
	}
	repoURL, err := url.Parse(spec.Repo)
	if err != nil || repoURL.Scheme != "https" || !strings.EqualFold(repoURL.Hostname(), "github.com") {
		return "", errors.New("core repository is not an allowlisted GitHub URL")
	}
	repoParts := strings.Split(strings.Trim(repoURL.Path, "/"), "/")
	if len(repoParts) != 2 || !strings.EqualFold(apiParts[1], repoParts[0]) || !strings.EqualFold(apiParts[2], repoParts[1]) {
		return "", errors.New("release API and core repository do not match")
	}

	pageURL := "https://github.com/" + url.PathEscape(repoParts[0]) + "/" + url.PathEscape(repoParts[1]) + "/releases/latest"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, pageURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "BFR-WebUI-Go")

	var tag string
	pageClient := *coreHTTPClient
	pageClient.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if len(via) >= 5 {
			return errors.New("too many redirects while resolving latest release")
		}
		if req.URL.Scheme != "https" || !strings.EqualFold(req.URL.Hostname(), "github.com") || req.URL.User != nil {
			return errors.New("redirect to an untrusted GitHub release host refused")
		}
		parts := strings.Split(strings.Trim(req.URL.Path, "/"), "/")
		if len(parts) >= 4 && parts[0] != "" && parts[1] != "" && parts[2] == "releases" && parts[3] == "latest" && len(parts) == 4 {
			return nil // GitHub may redirect renamed repositories before redirecting to the release tag.
		}
		if len(parts) < 5 || parts[0] == "" || parts[1] == "" || parts[2] != "releases" || parts[3] != "tag" {
			return errors.New("GitHub latest-release redirect did not identify a release tag")
		}
		for _, segment := range parts[4:] {
			if segment == "" {
				return errors.New("GitHub latest-release redirect contained an empty tag segment")
			}
		}
		tag, err = url.PathUnescape(strings.Join(parts[4:], "/"))
		if err != nil || strings.TrimSpace(tag) == "" {
			return errors.New("GitHub latest-release redirect contained an invalid tag")
		}
		return http.ErrUseLastResponse
	}
	resp, err := pageClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if tag != "" {
		return normalizeReleaseTag(spec.ID, tag), nil
	}
	return "", fmt.Errorf("GitHub release page returned HTTP %d without a latest-release tag redirect", resp.StatusCode)
}

func normalizeReleaseTag(id CoreID, tag string) string {
	t := strings.TrimSpace(tag)
	if id == CoreHysteria {
		t = strings.TrimPrefix(t, "app/")
	}
	return t
}
