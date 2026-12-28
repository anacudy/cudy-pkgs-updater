package update

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"path"
	"regexp"
	"strings"

	core "github.com/anacudy/cudy-core"
)

const DefaultGitHubAPI = "https://api.github.com"

var (
	defaultVersionRE = regexp.MustCompile(`\d+(?:\.\d+)+`)
	archOrder        = []string{"x86", "x64", "arm64"}
)

type githubRelease struct {
	TagName    string        `json:"tag_name"`
	Draft      bool          `json:"draft"`
	Prerelease bool          `json:"prerelease"`
	Assets     []githubAsset `json:"assets"`
}

type githubAsset struct {
	Name               string  `json:"name"`
	BrowserDownloadURL string  `json:"browser_download_url"`
	Digest             *string `json:"digest"`
}

func officialGitHubAPI(base string) bool {
	return strings.TrimRight(base, "/") == DefaultGitHubAPI
}

func normalizeGitHubAPI(base string) string {
	base = strings.TrimSpace(base)
	if base == "" {
		return DefaultGitHubAPI
	}
	return strings.TrimRight(base, "/")
}

func fetchLatestRelease(ctx context.Context, client *http.Client, apiBase, repo, token string) (githubRelease, error) {
	url := apiBase + "/repos/" + repo + "/releases/latest"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return githubRelease{}, fmt.Errorf("building GitHub request: %w", err)
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "cudy-pkgs-updater")
	if token != "" && officialGitHubAPI(apiBase) {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	resp, err := client.Do(req)
	if err != nil {
		return githubRelease{}, fmt.Errorf("requesting %s: %w", url, err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return githubRelease{}, fmt.Errorf("reading GitHub response: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return githubRelease{}, fmt.Errorf("GitHub API %s returned %s", url, resp.Status)
	}

	var release githubRelease
	if err := json.Unmarshal(body, &release); err != nil {
		return githubRelease{}, fmt.Errorf("decoding GitHub release: %w", err)
	}
	if release.Draft || release.Prerelease {
		return githubRelease{}, fmt.Errorf("latest release for %s is draft or prerelease", repo)
	}
	if strings.TrimSpace(release.TagName) == "" {
		return githubRelease{}, fmt.Errorf("latest release for %s is missing tag_name", repo)
	}
	return release, nil
}

func updateGitHub(ctx context.Context, client *http.Client, apiBase, token string, m core.Manifest) (core.Manifest, error) {
	release, err := fetchLatestRelease(ctx, client, apiBase, m.Checkver.Repo, token)
	if err != nil {
		return core.Manifest{}, err
	}

	candidates, err := filterAssets(release.Assets, m.Checkver)
	if err != nil {
		return core.Manifest{}, err
	}

	version, err := githubVersion(m.Checkver, release, candidates)
	if err != nil {
		return core.Manifest{}, err
	}

	next := m
	next.Version = version
	next.Arch = make(map[string]core.Arch, len(archOrder))

	matched := 0
	for _, arch := range archOrder {
		asset, ok, err := selectAsset(arch, candidates, m.Checkver)
		if err != nil {
			return core.Manifest{}, err
		}
		if !ok {
			if _, existed := m.Arch[arch]; existed {
				return core.Manifest{}, fmt.Errorf("arch %s was present but no asset matched", arch)
			}
			continue
		}
		hash, err := assetSHA256(asset)
		if err != nil {
			return core.Manifest{}, err
		}
		if strings.TrimSpace(asset.BrowserDownloadURL) == "" {
			return core.Manifest{}, fmt.Errorf("asset %s is missing browser_download_url", asset.Name)
		}
		next.Arch[arch] = core.Arch{
			"neutral": {
				URL:    asset.BrowserDownloadURL,
				SHA256: hash,
			},
		}
		matched++
	}
	if matched == 0 {
		return core.Manifest{}, fmt.Errorf("no Windows assets matched")
	}
	return next, nil
}

func filterAssets(assets []githubAsset, checkver core.Checkver) ([]githubAsset, error) {
	var out []githubAsset
	for _, asset := range assets {
		name := asset.Name
		if checkver.Include != "" {
			ok, err := path.Match(checkver.Include, name)
			if err != nil {
				return nil, fmt.Errorf("invalid include glob %q: %w", checkver.Include, err)
			}
			if !ok {
				continue
			}
		}
		if checkver.Exclude != "" {
			ok, err := path.Match(checkver.Exclude, name)
			if err != nil {
				return nil, fmt.Errorf("invalid exclude glob %q: %w", checkver.Exclude, err)
			}
			if ok {
				continue
			}
		}
		if !isWindowsAsset(name) || isRejectedAsset(name) {
			continue
		}
		out = append(out, asset)
	}
	return out, nil
}

func githubVersion(checkver core.Checkver, release githubRelease, assets []githubAsset) (string, error) {
	if checkver.Asset != "" {
		re, err := regexp.Compile(checkver.Asset)
		if err != nil {
			return "", fmt.Errorf("invalid checkver.asset regex: %w", err)
		}
		var found string
		for _, asset := range assets {
			matches := re.FindStringSubmatch(asset.Name)
			if matches == nil {
				continue
			}
			if len(matches) < 2 || matches[1] == "" {
				return "", fmt.Errorf("checkver.asset matched %s without a capture group", asset.Name)
			}
			if found != "" && found != matches[1] {
				return "", fmt.Errorf("checkver.asset extracted multiple versions")
			}
			found = matches[1]
		}
		if found == "" {
			return "", fmt.Errorf("checkver.asset did not match any asset")
		}
		return found, nil
	}

	pattern := defaultVersionRE
	if checkver.Regex != "" {
		re, err := regexp.Compile(checkver.Regex)
		if err != nil {
			return "", fmt.Errorf("invalid checkver.regex: %w", err)
		}
		pattern = re
	}
	matches := pattern.FindStringSubmatch(release.TagName)
	if matches == nil {
		return "", fmt.Errorf("could not extract version from tag %s", release.TagName)
	}
	if len(matches) > 1 && matches[1] != "" {
		return matches[1], nil
	}
	return matches[0], nil
}

func selectAsset(arch string, assets []githubAsset, checkver core.Checkver) (githubAsset, bool, error) {
	var hits []githubAsset
	for _, asset := range assets {
		ok, err := assetMatchesArch(arch, asset.Name, checkver)
		if err != nil {
			return githubAsset{}, false, err
		}
		if ok {
			hits = append(hits, asset)
		}
	}
	hits = preferPortable(hits)
	switch len(hits) {
	case 0:
		return githubAsset{}, false, nil
	case 1:
		return hits[0], true, nil
	default:
		names := make([]string, len(hits))
		for i, hit := range hits {
			names[i] = hit.Name
		}
		return githubAsset{}, false, fmt.Errorf("arch %s matched multiple assets: %s", arch, strings.Join(names, ", "))
	}
}

func assetMatchesArch(arch, name string, checkver core.Checkver) (bool, error) {
	if pattern, ok := checkver.Arch[arch]; ok && pattern != "" {
		re, err := regexp.Compile(pattern)
		if err != nil {
			return false, fmt.Errorf("invalid checkver.arch.%s regex: %w", arch, err)
		}
		return re.MatchString(name), nil
	}
	return defaultArchMatch(arch, name), nil
}

func defaultArchMatch(arch, name string) bool {
	n := strings.ToLower(name)
	switch arch {
	case "x64":
		return containsAny(n, "x86_64", "amd64", "win64", "64-bit", "x64")
	case "x86":
		if containsAny(n, "x86_64", "amd64", "win64", "64-bit", "x64") {
			return false
		}
		return containsAny(n, "x86", "386", "win32", "32-bit", "i686")
	case "arm64":
		return containsAny(n, "arm64", "aarch64", "winarm64")
	default:
		return false
	}
}

func preferPortable(assets []githubAsset) []githubAsset {
	var preferred []githubAsset
	for _, asset := range assets {
		if isPortableAsset(asset.Name) {
			preferred = append(preferred, asset)
		}
	}
	if len(preferred) > 0 {
		return preferred
	}
	return assets
}

func isPortableAsset(name string) bool {
	n := strings.ToLower(name)
	return strings.Contains(n, "portable") ||
		strings.HasSuffix(n, ".zip") ||
		strings.Contains(n, ".7z")
}

func isWindowsAsset(name string) bool {
	n := strings.ToLower(name)
	if containsAny(n, "linux", "darwin", "macos", "osx", "android", "freebsd") {
		return false
	}
	if hasAnySuffix(n, ".deb", ".rpm", ".apk", ".dmg", ".pkg", ".appimage", ".tar.gz", ".tgz") {
		return false
	}
	return containsAny(n, "windows", "win32", "win64", "winarm64", "win-", "-win", ".win.", "portable") ||
		hasAnySuffix(n, ".exe", ".zip", ".msi", ".msix", ".7z")
}

func isRejectedAsset(name string) bool {
	n := strings.ToLower(name)
	return containsAny(n, "checksum", "sha256sums", "sha512sums", ".sig", ".pdb", "pdb.zip") ||
		hasAnySuffix(n, ".sha256", ".sha512", ".asc", ".sig") ||
		strings.Contains(n, "source")
}

func assetSHA256(asset githubAsset) (string, error) {
	if asset.Digest == nil || strings.TrimSpace(*asset.Digest) == "" {
		return "", fmt.Errorf("asset %s is missing digest", asset.Name)
	}
	digest := strings.TrimSpace(*asset.Digest)
	digest = strings.TrimPrefix(strings.ToLower(digest), "sha256:")
	if len(digest) != 64 {
		return "", fmt.Errorf("asset %s digest is not sha256", asset.Name)
	}
	return digest, nil
}

func containsAny(s string, parts ...string) bool {
	for _, part := range parts {
		if strings.Contains(s, part) {
			return true
		}
	}
	return false
}

func hasAnySuffix(s string, suffixes ...string) bool {
	for _, suffix := range suffixes {
		if strings.HasSuffix(s, suffix) {
			return true
		}
	}
	return false
}
