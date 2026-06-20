package stack

import (
	"os/exec"
	"reflect"
	"testing"

	"github.com/marcoacierno/stack/internal/gitx"
)

func newGitAt(dir string) *gitx.Git { return &gitx.Git{Dir: dir} }

func TestBuildLinear(t *testing.T) {
	tr, err := BuildTree("main", map[string]string{"a": "main", "b": "a", "c": "b"})
	if err != nil {
		t.Fatal(err)
	}
	if got := tr.ChildrenOf("main"); !reflect.DeepEqual(got, []string{"a"}) {
		t.Errorf("ChildrenOf(main) = %v, want [a]", got)
	}
	if got := tr.ChildrenOf("a"); !reflect.DeepEqual(got, []string{"b"}) {
		t.Errorf("ChildrenOf(a) = %v, want [b]", got)
	}
	if got := tr.Ancestors("c"); !reflect.DeepEqual(got, []string{"b", "a", "main"}) {
		t.Errorf("Ancestors(c) = %v, want [b a main]", got)
	}
	if got := tr.Descendants("main"); !reflect.DeepEqual(got, []string{"a", "b", "c"}) {
		t.Errorf("Descendants(main) = %v, want [a b c]", got)
	}
}

func TestStackOrderConsistent(t *testing.T) {
	// Linear main <- a <- b <- c. From any branch, submitting yields the whole
	// stack in the same bottom-to-top order.
	tr, err := BuildTree("main", map[string]string{"a": "main", "b": "a", "c": "b"})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"a", "b", "c"}
	for _, from := range []string{"a", "b", "c"} {
		if got := tr.StackOrder(from); !reflect.DeepEqual(got, want) {
			t.Errorf("StackOrder(%q) = %v, want %v", from, got, want)
		}
	}
}

func TestBuildBranching(t *testing.T) {
	tr, err := BuildTree("main", map[string]string{"a": "main", "b": "a", "c": "a"})
	if err != nil {
		t.Fatal(err)
	}
	if got := tr.ChildrenOf("a"); !reflect.DeepEqual(got, []string{"b", "c"}) {
		t.Errorf("ChildrenOf(a) = %v, want [b c] (sorted)", got)
	}
}

func TestCycleDetected(t *testing.T) {
	if _, err := BuildTree("main", map[string]string{"a": "b", "b": "a"}); err == nil {
		t.Fatal("expected cycle error, got nil")
	}
}

func TestOrphanExcluded(t *testing.T) {
	// "a" points at "x", which has no parent and is not trunk -> orphan.
	tr, err := BuildTree("main", map[string]string{"a": "x"})
	if err != nil {
		t.Fatalf("orphans should not be a fatal error: %v", err)
	}
	if !reflect.DeepEqual(tr.Orphans, []string{"a"}) {
		t.Errorf("Orphans = %v, want [a]", tr.Orphans)
	}
	if len(tr.ChildrenOf("main")) != 0 {
		t.Errorf("orphan should not appear under trunk")
	}
}

func TestDetectTrunkFallback(t *testing.T) {
	dir := t.TempDir()
	for _, args := range [][]string{
		{"init", "-q", "-b", "main"},
		{"config", "user.email", "t@t"},
		{"config", "user.name", "t"},
		{"commit", "-q", "--allow-empty", "-m", "init"},
	} {
		c := exec.Command("git", args...)
		c.Dir = dir
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("setup %v: %v\n%s", args, err, out)
		}
	}
	g := newGitAt(dir)
	trunk, err := DetectTrunk(g, "")
	if err != nil {
		t.Fatal(err)
	}
	if trunk != "main" {
		t.Fatalf("DetectTrunk = %q, want main (fallback)", trunk)
	}
	// Override wins.
	if got, _ := DetectTrunk(g, "develop"); got != "develop" {
		t.Fatalf("DetectTrunk override = %q, want develop", got)
	}
}
