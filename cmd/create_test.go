package cmd

import (
	"os/exec"
	"testing"

	"github.com/marcoacierno/stack/internal/gitx"
	"github.com/marcoacierno/stack/internal/stack"
)

// chdirTestRepo creates a temp git repo with one commit on "main" and chdirs
// into it for the duration of the test.
func chdirTestRepo(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	for _, args := range [][]string{
		{"init", "-q", "-b", "main"},
		{"config", "user.email", "test@example.com"},
		{"config", "user.name", "Test"},
		{"commit", "-q", "--allow-empty", "-m", "init"},
	} {
		c := exec.Command("git", args...)
		c.Dir = dir
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("setup git %v: %v\n%s", args, err, out)
		}
	}
	t.Chdir(dir)
}

func TestCreateInRepo(t *testing.T) {
	chdirTestRepo(t)

	if _, err := run("create", "feat"); err != nil {
		t.Fatalf("create: %v", err)
	}

	g := &gitx.Git{}
	if br, _ := g.CurrentBranch(); br != "feat" {
		t.Fatalf("current branch = %q, want feat", br)
	}
	if p, _ := stack.GetParent(g, "feat"); p != "main" {
		t.Fatalf("stackParent of feat = %q, want main", p)
	}
}

func TestCreateExistingFails(t *testing.T) {
	chdirTestRepo(t)

	if _, err := run("create", "feat"); err != nil {
		t.Fatalf("first create: %v", err)
	}
	// Back to a branch where "feat" already exists.
	if _, err := run("create", "feat"); err == nil {
		t.Fatal("expected error creating an existing branch, got nil")
	}
}

func TestCreateDryRun(t *testing.T) {
	chdirTestRepo(t)

	if _, err := run("--dry-run", "create", "feat"); err != nil {
		t.Fatalf("dry-run create: %v", err)
	}
	g := &gitx.Git{}
	if exists, _ := g.BranchExists("feat"); exists {
		t.Fatal("dry-run create made a branch")
	}
}
