package cli

import (
	"bytes"
	"strings"
	"testing"
)

func TestRootHelp(t *testing.T) {
	var output bytes.Buffer

	cmd := NewRootCmd()

	cmd.SetOut(&output)
	cmd.SetErr(&output)
	cmd.SetArgs([]string{"--help"})

	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(output.String(), "videopipe") {
		t.Fatal("expected videopipe in help output")
	}
}

func TestVersion(t *testing.T) {
	var output bytes.Buffer

	cmd := NewRootCmd()

	cmd.SetOut(&output)
	cmd.SetErr(&output)
	cmd.SetArgs([]string{"version"})

	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(output.String(), "VideoPipe:") {
		t.Fatal("expected version information")
	}
}

func TestRunMissingArgument(t *testing.T) {
	cmd := NewRootCmd()
	cmd.SetArgs([]string{"run"})

	if err := cmd.Execute(); err == nil {
		t.Fatal("expected missing argument error")
	}
}

func TestInvalidWorkers(t *testing.T) {
	cmd := NewRootCmd()

	cmd.SetArgs([]string{
		"run",
		"workflow.yaml",
		"--workers", "0",
	})

	err := cmd.Execute()

	if err == nil {
		t.Fatal("expected invalid workers error")
	}

	if !strings.Contains(err.Error(), "workers") {
		t.Fatalf("unexpected error: %v", err)
	}
}
