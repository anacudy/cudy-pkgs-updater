package build

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	core "github.com/anacudy/cudy-core"
)

// Options controls one index build.
type Options struct {
	PkgsDir string
	OutPath string
	Stdout  io.Writer
}

// Run loads every manifest in Options.PkgsDir and writes a sqlite index.
func Run(opts Options) error {
	if opts.Stdout == nil {
		opts.Stdout = io.Discard
	}

	packages, err := loadPackages(opts.PkgsDir)
	if err != nil {
		return err
	}
	if err := core.WriteIndex(opts.OutPath, packages); err != nil {
		return err
	}
	fmt.Fprintf(opts.Stdout, "built %s packages=%d\n", opts.OutPath, len(packages))
	return nil
}

func loadPackages(pkgsDir string) (map[string]core.Manifest, error) {
	manifestsDir := filepath.Join(pkgsDir, "manifests")
	entries, err := os.ReadDir(manifestsDir)
	if err != nil {
		return nil, fmt.Errorf("reading manifests dir %s: %w", manifestsDir, err)
	}

	var names []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if strings.HasSuffix(strings.ToLower(name), ".yaml") {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	if len(names) == 0 {
		return nil, fmt.Errorf("no manifests found in %s", manifestsDir)
	}

	packages := make(map[string]core.Manifest, len(names))
	for _, name := range names {
		path := filepath.Join(manifestsDir, name)
		manifest, err := core.Load(path)
		if err != nil {
			return nil, err
		}
		id := strings.TrimSuffix(name, filepath.Ext(name))
		packages[id] = manifest
	}
	return packages, nil
}
