package stack

import (
	"errors"
	"fmt"
	"sort"

	"github.com/marcoacierno/stack/internal/gitx"
)

// Tree is the parent/child structure of managed branches rooted at trunk.
type Tree struct {
	Trunk    string
	Orphans  []string // branches whose parent chain never reaches trunk
	parent   map[string]string
	children map[string][]string
}

// BuildTree constructs a Tree from a branch->parent map (only managed branches
// appear as keys; trunk is not a key). Branches whose chain never reaches trunk
// are recorded as Orphans and excluded. A cycle is a fatal error.
func BuildTree(trunk string, parents map[string]string) (*Tree, error) {
	t := &Tree{
		Trunk:    trunk,
		parent:   make(map[string]string),
		children: make(map[string][]string),
	}

	reachable := make(map[string]bool)
	for b := range parents {
		visited := map[string]bool{b: true}
		cur, ok := b, false
		for {
			p, exists := parents[cur]
			if !exists {
				ok = cur == trunk
				break
			}
			if p == trunk {
				ok = true
				break
			}
			if visited[p] {
				return nil, fmt.Errorf("cycle detected in stack involving %q", b)
			}
			visited[p] = true
			cur = p
		}
		if ok {
			reachable[b] = true
		} else {
			t.Orphans = append(t.Orphans, b)
		}
	}
	sort.Strings(t.Orphans)

	for b := range reachable {
		p := parents[b]
		t.parent[b] = p
		t.children[p] = append(t.children[p], b)
	}
	for k := range t.children {
		sort.Strings(t.children[k])
	}
	return t, nil
}

// Parent returns the recorded parent of branch, or "" if none.
func (t *Tree) Parent(branch string) string { return t.parent[branch] }

// ChildrenOf returns the direct children of branch, sorted.
func (t *Tree) ChildrenOf(branch string) []string {
	c := t.children[branch]
	out := make([]string, len(c))
	copy(out, c)
	return out
}

// Ancestors returns branch's ancestors from nearest parent up to and including
// trunk.
func (t *Tree) Ancestors(branch string) []string {
	var out []string
	cur := branch
	for {
		p, ok := t.parent[cur]
		if !ok {
			break
		}
		out = append(out, p)
		if p == t.Trunk {
			break
		}
		cur = p
	}
	return out
}

// Descendants returns all transitive children of branch in sorted, breadth-first
// order.
func (t *Tree) Descendants(branch string) []string {
	var out []string
	queue := t.ChildrenOf(branch)
	for len(queue) > 0 {
		b := queue[0]
		queue = queue[1:]
		out = append(out, b)
		queue = append(queue, t.ChildrenOf(b)...)
	}
	sort.Strings(out)
	return out
}

// StackOrder returns the full stack containing branch — its trunk-exclusive
// ancestors (base first), then branch, then its descendants (parent before
// child) — ordered bottom to top. From any branch in a linear stack this yields
// the same list, so submitting from anywhere submits the whole stack.
func (t *Tree) StackOrder(branch string) []string {
	var order []string
	anc := t.Ancestors(branch) // [parent, ..., trunk]
	for i := len(anc) - 1; i >= 0; i-- {
		if anc[i] != t.Trunk {
			order = append(order, anc[i])
		}
	}
	order = append(order, branch)
	order = append(order, t.preorder(branch)...)
	return order
}

func (t *Tree) preorder(branch string) []string {
	var out []string
	for _, c := range t.ChildrenOf(branch) {
		out = append(out, c)
		out = append(out, t.preorder(c)...)
	}
	return out
}

// DetectTrunk resolves the trunk branch: an explicit override wins, else
// origin/HEAD, else the first of main/master that exists.
func DetectTrunk(g *gitx.Git, override string) (string, error) {
	if override != "" {
		return override, nil
	}
	if h, err := g.OriginHead(); err == nil && h != "" {
		return h, nil
	}
	for _, candidate := range []string{"main", "master"} {
		if ok, _ := g.BranchExists(candidate); ok {
			return candidate, nil
		}
	}
	return "", errors.New("cannot detect trunk branch; pass --trunk")
}

// Load reads all branches and their stack metadata from git and builds the Tree.
func Load(g *gitx.Git, trunkOverride string) (*Tree, error) {
	trunk, err := DetectTrunk(g, trunkOverride)
	if err != nil {
		return nil, err
	}
	branches, err := g.ListBranches()
	if err != nil {
		return nil, err
	}
	parents := make(map[string]string)
	for _, b := range branches {
		if b == trunk {
			continue
		}
		p, err := GetParent(g, b)
		if err != nil {
			return nil, err
		}
		if p != "" {
			parents[b] = p
		}
	}
	return BuildTree(trunk, parents)
}
