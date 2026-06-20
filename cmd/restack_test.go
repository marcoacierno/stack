package cmd

import (
	"errors"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func gitOut(t *testing.T, args ...string) string {
	t.Helper()
	c := exec.Command("git", args...)
	out, err := c.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return string(out)
}

func isExit3(err error) bool {
	var ec exitError
	return errors.As(err, &ec) && ec.code == 3
}

func inRebase() bool {
	for _, d := range []string{".git/rebase-merge", ".git/rebase-apply"} {
		if _, err := os.Stat(d); err == nil {
			return true
		}
	}
	return false
}

// TestRestackContinueMultiBranch guards the central stacked-PR loop: a conflict
// on a lower branch must not corrupt the rebase of branches above it when the
// user runs `restack --continue`. The fix persists each branch's original base,
// so --continue resumes from saved state instead of re-deriving (which would
// replay already-resolved commits and conflict again).
func TestRestackContinueMultiBranch(t *testing.T) {
	work := t.TempDir()
	origin := t.TempDir()
	t.Chdir(work)
	t.Setenv("GIT_AUTHOR_NAME", "t")
	t.Setenv("GIT_AUTHOR_EMAIL", "t@t")
	t.Setenv("GIT_COMMITTER_NAME", "t")
	t.Setenv("GIT_COMMITTER_EMAIL", "t@t")

	gitDo(t, "init", "-q", "--bare", origin)
	gitDo(t, "init", "-q", "-b", "main")
	if err := os.WriteFile("shared.txt", []byte("base\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitDo(t, "add", "-A")
	gitDo(t, "commit", "-q", "-m", "init")
	gitDo(t, "remote", "add", "origin", origin)
	gitDo(t, "push", "-q", "origin", "main")

	// main <- A (edits shared) <- B (adds an unrelated file)
	mustRun(t, "create", "A")
	if err := os.WriteFile("shared.txt", []byte("A-version\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitDo(t, "add", "-A")
	gitDo(t, "commit", "-q", "-m", "A edits shared")

	mustRun(t, "create", "B")
	if err := os.WriteFile("other.txt", []byte("b\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitDo(t, "add", "-A")
	gitDo(t, "commit", "-q", "-m", "B adds other")

	// Advance origin/main with a conflicting edit to shared.txt.
	gitDo(t, "fetch", "-q", "origin")
	gitDo(t, "switch", "-q", "--detach", "origin/main")
	if err := os.WriteFile("shared.txt", []byte("trunk-version\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitDo(t, "add", "-A")
	gitDo(t, "commit", "-q", "-m", "trunk edits shared")
	gitDo(t, "push", "-q", "origin", "HEAD:main")
	gitDo(t, "switch", "-q", "B")

	// First restack stops on the conflict in A.
	if _, err := run("restack", "--yes"); !isExit3(err) {
		t.Fatalf("expected exit-3 conflict on A, got %v", err)
	}
	if !inRebase() {
		t.Fatal("expected a rebase in progress after the conflict")
	}

	// Resolve A and continue.
	if err := os.WriteFile("shared.txt", []byte("resolved\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitDo(t, "add", "shared.txt")

	if _, err := run("restack", "--continue"); err != nil {
		t.Fatalf("continue should finish B cleanly, got %v", err)
	}
	if inRebase() {
		t.Fatal("rebase still in progress after --continue")
	}

	// B must carry exactly its own commit on top of the rebased A — no second
	// conflict, no duplicated A commit.
	blog := gitOut(t, "log", "--oneline", "B")
	if got := strings.Count(blog, "A edits shared"); got != 1 {
		t.Errorf("A's commit should appear once in B, got %d:\n%s", got, blog)
	}
	if !strings.Contains(blog, "B adds other") {
		t.Errorf("B missing its own commit:\n%s", blog)
	}
	if !strings.Contains(blog, "trunk edits shared") {
		t.Errorf("B not rebased onto advanced trunk:\n%s", blog)
	}
	if cur := current(t); cur != "B" {
		t.Errorf("current branch = %s, want B restored", cur)
	}
}
