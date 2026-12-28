package update

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	core "github.com/anacudy/cudy-core"
)

func TestUpdateGitHubDefaultSelection(t *testing.T) {
	digest := strings.Repeat("a", 64)
	release := githubRelease{
		TagName: "v2.109.0",
		Assets: []githubAsset{
			asset("gh_2.109.0_linux_amd64.tar.gz", "https://github.com/cli/cli/releases/download/v2.109.0/gh_2.109.0_linux_amd64.tar.gz", digest),
			asset("gh_2.109.0_windows_386.zip", "https://github.com/cli/cli/releases/download/v2.109.0/gh_2.109.0_windows_386.zip", digest),
			asset("gh_2.109.0_windows_386.msi", "https://github.com/cli/cli/releases/download/v2.109.0/gh_2.109.0_windows_386.msi", digest),
			asset("gh_2.109.0_windows_amd64.zip", "https://github.com/cli/cli/releases/download/v2.109.0/gh_2.109.0_windows_amd64.zip", digest),
			asset("gh_2.109.0_windows_amd64.msi", "https://github.com/cli/cli/releases/download/v2.109.0/gh_2.109.0_windows_amd64.msi", digest),
			asset("gh_2.109.0_windows_arm64.zip", "https://github.com/cli/cli/releases/download/v2.109.0/gh_2.109.0_windows_arm64.zip", digest),
			asset("gh_2.109.0_checksums.txt", "https://github.com/cli/cli/releases/download/v2.109.0/gh_2.109.0_checksums.txt", digest),
		},
	}

	client, apiBase := releaseClient(t, release, "")
	got, err := updateGitHub(context.Background(), client, apiBase, "", core.Manifest{
		Version: "2.108.0",
		Arch: map[string]core.Arch{
			"x86":   {"neutral": {URL: "https://example.invalid/old", SHA256: digest}},
			"x64":   {"neutral": {URL: "https://example.invalid/old", SHA256: digest}},
			"arm64": {"neutral": {URL: "https://example.invalid/old", SHA256: digest}},
		},
		Checkver: core.Checkver{Type: "github", Repo: "cli/cli"},
	})
	if err != nil {
		t.Fatalf("updateGitHub() error = %v", err)
	}
	if got.Version != "2.109.0" {
		t.Fatalf("version = %q, want 2.109.0", got.Version)
	}
	if got.Arch["x64"]["neutral"].URL != "https://github.com/cli/cli/releases/download/v2.109.0/gh_2.109.0_windows_amd64.zip" {
		t.Fatalf("x64 url = %q", got.Arch["x64"]["neutral"].URL)
	}
}

func TestUpdateGitHubIncludeAndAssetVersion(t *testing.T) {
	digest := strings.Repeat("b", 64)
	release := githubRelease{
		TagName: "v2.56.1.windows.2",
		Assets: []githubAsset{
			asset("PortableGit-2.56.1.2-64-bit.7z.exe", "https://github.com/git-for-windows/git/releases/download/v2.56.1.windows.2/PortableGit-2.56.1.2-64-bit.7z.exe", digest),
			asset("PortableGit-2.56.1.2-arm64.7z.exe", "https://github.com/git-for-windows/git/releases/download/v2.56.1.windows.2/PortableGit-2.56.1.2-arm64.7z.exe", digest),
			asset("MinGit-2.56.1.2-64-bit.zip", "https://github.com/git-for-windows/git/releases/download/v2.56.1.windows.2/MinGit-2.56.1.2-64-bit.zip", digest),
		},
	}

	client, apiBase := releaseClient(t, release, "")
	got, err := updateGitHub(context.Background(), client, apiBase, "", core.Manifest{
		Version: "2.56.1.2",
		Arch: map[string]core.Arch{
			"x64":   {"neutral": {URL: "https://example.invalid/old", SHA256: digest}},
			"arm64": {"neutral": {URL: "https://example.invalid/old", SHA256: digest}},
		},
		Checkver: core.Checkver{
			Type:    "github",
			Repo:    "git-for-windows/git",
			Include: "PortableGit-*",
			Asset:   `PortableGit-([\d.]+)-64-bit\.7z\.exe`,
		},
	})
	if err != nil {
		t.Fatalf("updateGitHub() error = %v", err)
	}
	if got.Version != "2.56.1.2" {
		t.Fatalf("version = %q, want 2.56.1.2", got.Version)
	}
}

func TestUpdateGitHubMissingDigest(t *testing.T) {
	release := githubRelease{
		TagName: "v1.0.0",
		Assets: []githubAsset{
			{Name: "app-windows-amd64.zip", BrowserDownloadURL: "https://github.com/example/app/releases/download/v1.0.0/app-windows-amd64.zip"},
		},
	}
	client, apiBase := releaseClient(t, release, "")
	_, err := updateGitHub(context.Background(), client, apiBase, "", core.Manifest{
		Version: "1.0.0",
		Arch: map[string]core.Arch{
			"x64": {"neutral": {URL: "https://example.invalid/old", SHA256: strings.Repeat("c", 64)}},
		},
		Checkver: core.Checkver{Type: "github", Repo: "example/app"},
	})
	if err == nil || !strings.Contains(err.Error(), "missing digest") {
		t.Fatalf("error = %v, want missing digest", err)
	}
}

func TestUpdateGitHubMultipleAssets(t *testing.T) {
	digest := strings.Repeat("d", 64)
	release := githubRelease{
		TagName: "v1.0.0",
		Assets: []githubAsset{
			asset("app-windows-amd64.zip", "https://github.com/example/app/releases/download/v1.0.0/app-windows-amd64.zip", digest),
			asset("app-win-x64.zip", "https://github.com/example/app/releases/download/v1.0.0/app-win-x64.zip", digest),
		},
	}
	client, apiBase := releaseClient(t, release, "")
	_, err := updateGitHub(context.Background(), client, apiBase, "", core.Manifest{
		Version: "1.0.0",
		Arch: map[string]core.Arch{
			"x64": {"neutral": {URL: "https://example.invalid/old", SHA256: digest}},
		},
		Checkver: core.Checkver{Type: "github", Repo: "example/app"},
	})
	if err == nil || !strings.Contains(err.Error(), "multiple assets") {
		t.Fatalf("error = %v, want multiple assets", err)
	}
}

func TestProxyRequestOmitsTokenAndKeepsOfficialURL(t *testing.T) {
	digest := strings.Repeat("e", 64)
	var gotAuth string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		_ = json.NewEncoder(w).Encode(githubRelease{
			TagName: "v1.2.3",
			Assets: []githubAsset{
				asset("tool-windows-amd64.zip", "https://github.com/example/tool/releases/download/v1.2.3/tool-windows-amd64.zip", digest),
			},
		})
	}))
	t.Cleanup(server.Close)

	got, err := updateGitHub(context.Background(), server.Client(), server.URL, "secret-token", core.Manifest{
		Version: "1.2.3",
		Arch: map[string]core.Arch{
			"x64": {"neutral": {URL: "https://example.invalid/old", SHA256: digest}},
		},
		Checkver: core.Checkver{Type: "github", Repo: "example/tool"},
	})
	if err != nil {
		t.Fatalf("updateGitHub() error = %v", err)
	}
	if gotAuth != "" {
		t.Fatalf("Authorization = %q, want empty for proxy API", gotAuth)
	}
	if got.Arch["x64"]["neutral"].URL != "https://github.com/example/tool/releases/download/v1.2.3/tool-windows-amd64.zip" {
		t.Fatalf("url = %q", got.Arch["x64"]["neutral"].URL)
	}
}

func TestRunWritesManifest(t *testing.T) {
	digest := strings.Repeat("f", 64)
	dir := t.TempDir()
	manifests := filepath.Join(dir, "manifests")
	if err := os.Mkdir(manifests, 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(manifests, "gh.yaml")
	if err := core.Save(path, core.Manifest{
		Version: "2.108.0",
		Arch: map[string]core.Arch{
			"x64": {"neutral": {URL: "https://example.invalid/old", SHA256: digest}},
		},
		Checkver: core.Checkver{Type: "github", Repo: "cli/cli"},
	}); err != nil {
		t.Fatal(err)
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/repos/cli/cli/releases/latest" {
			t.Errorf("path = %s", r.URL.Path)
		}
		_ = json.NewEncoder(w).Encode(githubRelease{
			TagName: "v2.109.0",
			Assets: []githubAsset{
				asset("gh_2.109.0_windows_amd64.zip", "https://github.com/cli/cli/releases/download/v2.109.0/gh_2.109.0_windows_amd64.zip", digest),
			},
		})
	}))
	t.Cleanup(server.Close)

	var stdout strings.Builder
	err := Run(context.Background(), Options{
		PkgsDir:    dir,
		ID:         "gh",
		GitHubAPI:  server.URL,
		HTTPClient: server.Client(),
		Stdout:     &stdout,
	})
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if !strings.Contains(stdout.String(), "updated gh 2.108.0 -> 2.109.0") {
		t.Fatalf("stdout = %q", stdout.String())
	}

	got, err := core.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got.Version != "2.109.0" {
		t.Fatalf("saved version = %q", got.Version)
	}
}

func asset(name, url, digest string) githubAsset {
	value := "sha256:" + digest
	return githubAsset{Name: name, BrowserDownloadURL: url, Digest: &value}
}

func releaseClient(t *testing.T, release githubRelease, wantAuth string) (*http.Client, string) {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if wantAuth != "" && r.Header.Get("Authorization") != wantAuth {
			t.Errorf("Authorization = %q, want %q", r.Header.Get("Authorization"), wantAuth)
		}
		_ = json.NewEncoder(w).Encode(release)
	}))
	t.Cleanup(server.Close)
	return server.Client(), server.URL
}
