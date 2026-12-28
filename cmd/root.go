package cmd

import (
	"errors"
	"strings"

	"github.com/spf13/cobra"
)

// NewRootCmd builds the cudy-pkgs-updater command tree.
func NewRootCmd() *cobra.Command {
	rootCmd := &cobra.Command{
		Use:           "cudy-pkgs-updater",
		Short:         "Update cudy package manifests",
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	rootCmd.AddCommand(NewUpdateCmd())
	rootCmd.AddCommand(NewBuildCmd())
	return rootCmd
}

// IsUsageError reports whether err is a CLI usage problem.
func IsUsageError(err error) bool {
	if err == nil {
		return false
	}
	var usage usageError
	if errors.As(err, &usage) {
		return true
	}
	msg := err.Error()
	return strings.Contains(msg, "required flag") ||
		strings.Contains(msg, "unknown command") ||
		strings.Contains(msg, "unknown flag") ||
		strings.Contains(msg, "unknown shorthand")
}

type usageError struct {
	error
}

func (e usageError) Unwrap() error {
	return e.error
}
