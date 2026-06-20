package stack

import (
	"os/exec"
	"testing"

	"github.com/marcoacierno/stack/internal/gitx"
)

func newTestGit(t *testing.T) *gitx.Git {
	t.Helper()
	dir := t.TempDir()
	c := exec.Command("git", "init", "-q", "-b", "main")
	c.Dir = dir
	if out, err := c.CombinedOutput(); err != nil {
		t.Fatalf("git init: %v\n%s", err, out)
	}
	return &gitx.Git{Dir: dir}
}

func TestParentRoundTrip(t *testing.T) {
	g := newTestGit(t)

	if p, err := GetParent(g, "feat"); err != nil || p != "" {
		t.Fatalf("GetParent before set = %q,%v; want \"\",nil", p, err)
	}
	if err := SetParent(g, "feat", "main"); err != nil {
		t.Fatal(err)
	}
	if p, err := GetParent(g, "feat"); err != nil || p != "main" {
		t.Fatalf("GetParent = %q,%v; want main,nil", p, err)
	}
}
