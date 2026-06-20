package cmd

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/marcoacierno/stack/internal/gitx"
)

func gitDo(t *testing.T, args ...string) {
	t.Helper()
	c := exec.Command("git", args...)
	if out, err := c.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func current(t *testing.T) string {
	t.Helper()
	br, err := (&gitx.Git{}).CurrentBranch()
	if err != nil {
		t.Fatal(err)
	}
	return br
}

func TestNavUpDownLinear(t *testing.T) {
	chdirTestRepo(t)
	mustRun(t, "create", "a")
	mustRun(t, "create", "b") // main <- a <- b, current=b

	mustRun(t, "down")
	if current(t) != "a" {
		t.Fatalf("down from b -> %s, want a", current(t))
	}
	mustRun(t, "down")
	if current(t) != "main" {
		t.Fatalf("down from a -> %s, want main", current(t))
	}
	mustRun(t, "up")
	if current(t) != "a" {
		t.Fatalf("up from main -> %s, want a", current(t))
	}
	mustRun(t, "up")
	if current(t) != "b" {
		t.Fatalf("up from a -> %s, want b", current(t))
	}
}

func TestNavUpMultipleChildrenLists(t *testing.T) {
	chdirTestRepo(t)
	mustRun(t, "create", "a")
	gitDo(t, "switch", "a")
	mustRun(t, "create", "b") // b on a
	gitDo(t, "switch", "a")
	mustRun(t, "create", "c") // c on a
	gitDo(t, "switch", "a")   // current=a, children b,c

	out, err := run("up")
	if err != nil {
		t.Fatalf("up with multiple children should not error: %v", err)
	}
	if current(t) != "a" {
		t.Fatalf("up with ambiguous children moved to %s, want stay on a", current(t))
	}
	if !strings.Contains(out, "b") || !strings.Contains(out, "c") {
		t.Fatalf("expected listed children b and c, got:\n%s", out)
	}

	// Disambiguate with an argument.
	mustRun(t, "up", "c")
	if current(t) != "c" {
		t.Fatalf("up c -> %s, want c", current(t))
	}
}

func TestNavDownAtTrunkErrors(t *testing.T) {
	chdirTestRepo(t) // on main, no parent
	if _, err := run("down"); err == nil {
		t.Fatal("down at trunk should error")
	}
}

func mustRun(t *testing.T, args ...string) string {
	t.Helper()
	out, err := run(args...)
	if err != nil {
		t.Fatalf("run %v: %v", args, err)
	}
	return out
}
