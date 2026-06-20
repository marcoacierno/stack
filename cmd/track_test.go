package cmd

import (
	"testing"

	"github.com/marcoacierno/stack/internal/gitx"
	"github.com/marcoacierno/stack/internal/stack"
)

func TestTrackAndUntrack(t *testing.T) {
	chdirTestRepo(t)
	// A branch created with plain git has no stack metadata.
	gitDo(t, "switch", "-c", "solo")

	g := &gitx.Git{}
	if p, _ := stack.GetParent(g, "solo"); p != "" {
		t.Fatalf("solo should start untracked, parent=%q", p)
	}

	mustRun(t, "track") // defaults parent to trunk (main)
	if p, _ := stack.GetParent(g, "solo"); p != "main" {
		t.Fatalf("after track, parent=%q, want main", p)
	}

	mustRun(t, "untrack")
	if p, _ := stack.GetParent(g, "solo"); p != "" {
		t.Fatalf("after untrack, parent=%q, want empty", p)
	}
}

func TestTrackExplicitParent(t *testing.T) {
	chdirTestRepo(t)
	mustRun(t, "create", "a")
	gitDo(t, "switch", "-c", "solo", "main")

	mustRun(t, "track", "--parent", "a")
	g := &gitx.Git{}
	if p, _ := stack.GetParent(g, "solo"); p != "a" {
		t.Fatalf("after track --parent a, parent=%q, want a", p)
	}
}
