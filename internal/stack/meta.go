// Package stack holds the stacked-PR domain: branch metadata and the stack tree.
package stack

import (
	"fmt"

	"github.com/marcoacierno/stack/internal/gitx"
)

// parentKey is the git config subkey storing a branch's stack parent, yielding
// keys of the form branch.<name>.stackParent.
const parentKey = "stackParent"

func parentConfigKey(branch string) string {
	return fmt.Sprintf("branch.%s.%s", branch, parentKey)
}

// SetParent records parent as the stack parent of branch.
func SetParent(g *gitx.Git, branch, parent string) error {
	return g.ConfigSet(parentConfigKey(branch), parent)
}

// GetParent returns the recorded stack parent of branch, or "" if none is set.
func GetParent(g *gitx.Git, branch string) (string, error) {
	return g.ConfigGet(parentConfigKey(branch))
}

// UnsetParent removes the stack-parent metadata for branch.
func UnsetParent(g *gitx.Git, branch string) error {
	return g.ConfigUnset(parentConfigKey(branch))
}
