package cmd

import (
	"bytes"
	"strings"
	"testing"
)

// run builds a fresh root command, feeds it args, and captures stdout/stderr.
func run(args ...string) (string, error) {
	root := newRootCmd()
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetErr(&out)
	root.SetArgs(args)
	err := root.Execute()
	return out.String(), err
}

func TestVersionCommand(t *testing.T) {
	out, err := run("version")
	if err != nil {
		t.Fatalf("version returned error: %v", err)
	}
	if !strings.Contains(out, Version) {
		t.Fatalf("version output %q does not contain version %q", out, Version)
	}
}

func TestUnknownCommandErrors(t *testing.T) {
	if _, err := run("definitely-not-a-command"); err == nil {
		t.Fatal("expected error for unknown command, got nil")
	}
}

func TestGlobalFlagsRegistered(t *testing.T) {
	root := newRootCmd()
	for _, name := range []string{"trunk", "verbose", "dry-run"} {
		if root.PersistentFlags().Lookup(name) == nil {
			t.Errorf("global flag --%s not registered", name)
		}
	}
}
