package cmd

import (
	"github.com/anacudy/cudy-pkgs-updater/build"
	"github.com/spf13/cobra"
)

// NewBuildCmd builds the sqlite index subcommand.
func NewBuildCmd() *cobra.Command {
	var pkgs string
	var out string

	cmd := &cobra.Command{
		Use:   "build",
		Short: "Build a sqlite index from package manifests",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return build.Run(build.Options{
				PkgsDir: pkgs,
				OutPath: out,
				Stdout:  cmd.OutOrStdout(),
			})
		},
	}

	cmd.Flags().StringVar(&pkgs, "pkgs", "", "package repo root containing manifests/")
	cmd.Flags().StringVar(&out, "out", "", "output sqlite index path")
	_ = cmd.MarkFlagRequired("pkgs")
	_ = cmd.MarkFlagRequired("out")
	return cmd
}
