package update

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func listManifests(pkgsDir, id string) ([]string, error) {
	manifestsDir := filepath.Join(pkgsDir, "manifests")
	info, err := os.Stat(manifestsDir)
	if err != nil {
		return nil, fmt.Errorf("opening manifests dir %s: %w", manifestsDir, err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("manifests path %s is not a directory", manifestsDir)
	}

	if id != "" {
		if strings.ContainsAny(id, `/\`) {
			return nil, fmt.Errorf("invalid package id %q", id)
		}
		path := filepath.Join(manifestsDir, id+".yaml")
		if _, err := os.Stat(path); err != nil {
			return nil, fmt.Errorf("opening manifest %s: %w", path, err)
		}
		return []string{path}, nil
	}

	entries, err := os.ReadDir(manifestsDir)
	if err != nil {
		return nil, fmt.Errorf("reading manifests dir %s: %w", manifestsDir, err)
	}

	var paths []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if strings.HasSuffix(strings.ToLower(name), ".yaml") {
			paths = append(paths, filepath.Join(manifestsDir, name))
		}
	}
	sort.Strings(paths)
	if len(paths) == 0 {
		return nil, fmt.Errorf("no manifests found in %s", manifestsDir)
	}
	return paths, nil
}

func packageID(path string) string {
	base := filepath.Base(path)
	return strings.TrimSuffix(base, filepath.Ext(base))
}
