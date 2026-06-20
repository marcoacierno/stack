package stack

import "sort"

// RebaseStep is one branch to be rebased onto its parent.
type RebaseStep struct {
	Branch string
	Parent string
}

// RebasePlan returns the ordered rebase steps for the whole tree: every managed
// branch, parents before children, so each child rebases onto an
// already-rebased parent.
func (t *Tree) RebasePlan() []RebaseStep {
	var steps []RebaseStep
	for _, b := range t.preorder(t.Trunk) {
		steps = append(steps, RebaseStep{Branch: b, Parent: t.Parent(b)})
	}
	return steps
}

// MergeSyncResult describes the metadata changes when branches have merged.
type MergeSyncResult struct {
	Reparent map[string]string // branch -> new parent
	Drop     []string          // merged branches to untrack (sorted)
}

// MergeSync computes how to repair the tree when the given branches have been
// merged into trunk: each non-merged branch is reparented onto its nearest
// non-merged ancestor (trunk at the latest), and merged managed branches are
// dropped. It does not mutate anything.
func (t *Tree) MergeSync(merged map[string]bool) MergeSyncResult {
	res := MergeSyncResult{Reparent: map[string]string{}}
	for b, parent := range t.parent {
		if merged[b] {
			continue
		}
		np := parent
		for np != t.Trunk && merged[np] {
			np = t.parent[np]
		}
		if np != parent {
			res.Reparent[b] = np
		}
	}
	for b := range merged {
		if _, managed := t.parent[b]; managed {
			res.Drop = append(res.Drop, b)
		}
	}
	sort.Strings(res.Drop)
	return res
}
