package build

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	core "github.com/anacudy/cudy-core"
)

func TestBuildWritesIndex(t *testing.T) {
	pkgs := t.TempDir()
	manifests := filepath.Join(pkgs, "manifests")
	if err := os.Mkdir(manifests, 0o755); err != nil {
		t.Fatal(err)
	}
	copyExample(t, manifests, "gh.yaml")
	copyExample(t, manifests, "firefox.yaml")

	out := filepath.Join(t.TempDir(), "index.db")
	var stdout strings.Builder
	if err := Run(Options{PkgsDir: pkgs, OutPath: out, Stdout: &stdout}); err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if !strings.Contains(stdout.String(), "packages=2") {
		t.Fatalf("stdout = %q", stdout.String())
	}

	index, err := core.ReadIndex(out)
	if err != nil {
		t.Fatalf("ReadIndex() error = %v", err)
	}
	if len(index.Packages) != 2 {
		t.Fatalf("package count = %d, want 2", len(index.Packages))
	}
}

func copyExample(t *testing.T, destDir, name string) {
	t.Helper()
	src := filepath.Join("..", "..", "cudy-pkgs", "manifests", name)
	data, err := os.ReadFile(src)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(destDir, name), data, 0o644); err != nil {
		t.Fatal(err)
	}
}
