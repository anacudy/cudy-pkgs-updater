package update

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"time"

	core "github.com/anacudy/cudy-core"
)

// Options controls one update run.
type Options struct {
	PkgsDir    string
	ID         string
	GitHubAPI  string
	Token      string
	HTTPClient *http.Client
	Stdout     io.Writer
	Stderr     io.Writer
}

// Run updates one manifest or every manifest in Options.PkgsDir.
func Run(ctx context.Context, opts Options) error {
	if opts.Stdout == nil {
		opts.Stdout = io.Discard
	}
	if opts.Stderr == nil {
		opts.Stderr = io.Discard
	}
	if opts.HTTPClient == nil {
		opts.HTTPClient = &http.Client{Timeout: 30 * time.Second}
	}
	opts.GitHubAPI = normalizeGitHubAPI(opts.GitHubAPI)

	paths, err := listManifests(opts.PkgsDir, opts.ID)
	if err != nil {
		return err
	}

	failed := 0
	for _, path := range paths {
		if err := updateOne(ctx, opts, path); err != nil {
			failed++
			fmt.Fprintf(opts.Stdout, "failed %s: %v\n", packageID(path), err)
			fmt.Fprintf(opts.Stderr, "failed %s: %v\n", packageID(path), err)
		}
	}
	if failed > 0 {
		return fmt.Errorf("%d package(s) failed", failed)
	}
	return nil
}

func updateOne(ctx context.Context, opts Options, path string) error {
	current, err := core.Load(path)
	if err != nil {
		return err
	}

	var next core.Manifest
	switch current.Checkver.Type {
	case "github":
		next, err = updateGitHub(ctx, opts.HTTPClient, opts.GitHubAPI, opts.Token, current)
	case "json":
		next, err = updateJSON(current)
	default:
		err = fmt.Errorf("unsupported checkver.type %q", current.Checkver.Type)
	}
	if err != nil {
		return err
	}
	if err := core.Validate(next); err != nil {
		return err
	}
	if err := core.Save(path, next); err != nil {
		return err
	}

	id := packageID(path)
	if current.Version != next.Version {
		fmt.Fprintf(opts.Stdout, "updated %s %s -> %s\n", id, current.Version, next.Version)
		return nil
	}
	fmt.Fprintf(opts.Stdout, "wrote %s %s\n", id, next.Version)
	return nil
}
