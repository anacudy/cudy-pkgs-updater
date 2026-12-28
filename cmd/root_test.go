package cmd

import (
	"bytes"
	"strings"
	"testing"
)

func TestUpdateRequiresPkgs(t *testing.T) {
	root := NewRootCmd()
	root.SetArgs([]string{"update", "gh"})
	root.SetOut(&bytes.Buffer{})
	root.SetErr(&bytes.Buffer{})

	err := root.Execute()
	if err == nil {
		t.Fatal("Execute() error = nil, want missing --pkgs")
	}
	if !IsUsageError(err) {
		t.Fatalf("error = %v, want usage error", err)
	}
}

func TestUnknownCommand(t *testing.T) {
	root := NewRootCmd()
	root.SetArgs([]string{"publish"})
	root.SetOut(&bytes.Buffer{})
	root.SetErr(&bytes.Buffer{})

	err := root.Execute()
	if err == nil {
		t.Fatal("Execute() error = nil, want unknown command")
	}
	if !IsUsageError(err) {
		t.Fatalf("error = %v, want usage error", err)
	}
}

func TestBuildRequiresOut(t *testing.T) {
	root := NewRootCmd()
	root.SetArgs([]string{"build", "--pkgs", "pkgs"})
	root.SetOut(&bytes.Buffer{})
	root.SetErr(&bytes.Buffer{})

	err := root.Execute()
	if err == nil {
		t.Fatal("Execute() error = nil, want missing --out")
	}
	if !IsUsageError(err) {
		t.Fatalf("error = %v, want usage error", err)
	}
}

func TestUpdateHelpMentionsGitHubAPI(t *testing.T) {
	root := NewRootCmd()
	var stdout bytes.Buffer
	root.SetOut(&stdout)
	root.SetErr(&bytes.Buffer{})
	root.SetArgs([]string{"update", "--help"})

	if err := root.Execute(); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if !strings.Contains(stdout.String(), "--github-api") {
		t.Fatalf("help = %q, want --github-api", stdout.String())
	}
}
