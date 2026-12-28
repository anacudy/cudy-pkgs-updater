package cmd

import (
	"os"

	"github.com/anacudy/cudy-pkgs-updater/update"
	"github.com/spf13/cobra"
)

// NewUpdateCmd builds the update subcommand.
func NewUpdateCmd() *cobra.Command {
	var pkgs string
	var githubAPI string

	cmd := &cobra.Command{
		Use:   "update [id]",
		Short: "Update one manifest or every manifest in a package repo",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id := ""
			if len(args) == 1 {
				id = args[0]
			}
			return update.Run(cmd.Context(), update.Options{
				PkgsDir:   pkgs,
				ID:        id,
				GitHubAPI: githubAPI,
				Token:     os.Getenv("GITHUB_TOKEN"),
				Stdout:    cmd.OutOrStdout(),
				Stderr:    cmd.ErrOrStderr(),
			})
		},
	}

	cmd.Flags().StringVar(&pkgs, "pkgs", "", "package repo root containing manifests/")
	cmd.Flags().StringVar(&githubAPI, "github-api", update.DefaultGitHubAPI, "GitHub API base URL")
	_ = cmd.MarkFlagRequired("pkgs")
	return cmd
}
