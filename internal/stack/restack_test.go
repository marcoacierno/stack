package stack

import (
	"reflect"
	"testing"
)

func TestRebasePlanLinear(t *testing.T) {
	tr, _ := BuildTree("main", map[string]string{"a": "main", "b": "a", "c": "b"})
	want := []RebaseStep{{"a", "main"}, {"b", "a"}, {"c", "b"}}
	if got := tr.RebasePlan(); !reflect.DeepEqual(got, want) {
		t.Errorf("RebasePlan = %v, want %v", got, want)
	}
}

func TestRebasePlanBranchingParentsFirst(t *testing.T) {
	tr, _ := BuildTree("main", map[string]string{"a": "main", "b": "a", "c": "a"})
	got := tr.RebasePlan()
	// a must come before b and c (parent before children).
	pos := map[string]int{}
	for i, s := range got {
		pos[s.Branch] = i
	}
	if !(pos["a"] < pos["b"] && pos["a"] < pos["c"]) {
		t.Errorf("parent a not before children: %v", got)
	}
	for _, s := range got {
		if s.Parent != tr.Parent(s.Branch) {
			t.Errorf("step %v parent mismatch", s)
		}
	}
}

func TestMergeSyncReparentsAndDrops(t *testing.T) {
	// main <- a <- b, with a merged. b should reparent onto main; a dropped.
	tr, _ := BuildTree("main", map[string]string{"a": "main", "b": "a"})
	res := tr.MergeSync(map[string]bool{"a": true})

	if got := res.Reparent["b"]; got != "main" {
		t.Errorf("Reparent[b] = %q, want main", got)
	}
	if !reflect.DeepEqual(res.Drop, []string{"a"}) {
		t.Errorf("Drop = %v, want [a]", res.Drop)
	}
}

func TestMergeSyncSkipsChainedMerges(t *testing.T) {
	// main <- a <- b <- c, with a and b merged. c reparents onto main.
	tr, _ := BuildTree("main", map[string]string{"a": "main", "b": "a", "c": "b"})
	res := tr.MergeSync(map[string]bool{"a": true, "b": true})
	if got := res.Reparent["c"]; got != "main" {
		t.Errorf("Reparent[c] = %q, want main", got)
	}
	if !reflect.DeepEqual(res.Drop, []string{"a", "b"}) {
		t.Errorf("Drop = %v, want [a b]", res.Drop)
	}
}
