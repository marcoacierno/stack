package prbody

import (
	"strings"
	"testing"
)

func sampleEntries() []Entry {
	return []Entry{
		{Branch: "feat-c", PR: 3, Current: true},
		{Branch: "feat-b", PR: 2},
		{Branch: "feat-a", PR: 1},
	}
}

func TestRenderContainsMarkersAndEntries(t *testing.T) {
	block := Render(sampleEntries())
	for _, want := range []string{startMarker, endMarker, "#3", "#2", "#1", "feat-a"} {
		if !strings.Contains(block, want) {
			t.Errorf("rendered block missing %q:\n%s", want, block)
		}
	}
	if strings.HasSuffix(block, "\n") {
		t.Error("block should not end with a newline (so Replace stays idempotent)")
	}
}

func TestReplaceInsertsWhenAbsent(t *testing.T) {
	body := "Original PR description."
	block := Render(sampleEntries())
	out := Replace(body, block)
	if !strings.Contains(out, "Original PR description.") {
		t.Error("Replace dropped the original body")
	}
	if !strings.Contains(out, startMarker) {
		t.Error("Replace did not insert the block")
	}
}

func TestReplaceReplacesExisting(t *testing.T) {
	body := "Desc.\n\n" + Render([]Entry{{Branch: "old", PR: 9}})
	block := Render(sampleEntries())
	out := Replace(body, block)
	if strings.Contains(out, "#9") {
		t.Errorf("old block survived:\n%s", out)
	}
	if !strings.Contains(out, "#3") {
		t.Errorf("new block missing:\n%s", out)
	}
	if strings.Count(out, startMarker) != 1 {
		t.Errorf("expected exactly one nav block, got %d", strings.Count(out, startMarker))
	}
}

func TestReplaceIdempotent(t *testing.T) {
	body := "Desc."
	block := Render(sampleEntries())
	once := Replace(body, block)
	twice := Replace(once, block)
	if once != twice {
		t.Errorf("Replace not idempotent:\n--- once ---\n%s\n--- twice ---\n%s", once, twice)
	}
}
