package cmd

import (
	"strings"
	"testing"
)

func TestStatusShowsTreeAndCurrent(t *testing.T) {
	chdirTestRepo(t)

	if _, err := run("create", "feat-a"); err != nil {
		t.Fatal(err)
	}
	if _, err := run("create", "feat-b"); err != nil {
		t.Fatal(err)
	}

	out, err := run("status")
	if err != nil {
		t.Fatalf("status: %v", err)
	}
	for _, want := range []string{"main", "feat-a", "feat-b"} {
		if !strings.Contains(out, want) {
			t.Errorf("status output missing %q:\n%s", want, out)
		}
	}
	// feat-b is current (HEAD after the last create).
	for _, line := range strings.Split(out, "\n") {
		if strings.Contains(line, "feat-b") && !strings.HasPrefix(line, "* ") {
			t.Errorf("expected current marker on feat-b line, got %q", line)
		}
	}
}
