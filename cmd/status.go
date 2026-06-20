package cmd

import (
	"fmt"
	"strings"

	"github.com/marcoacierno/stack/internal/gitx"
	"github.com/marcoacierno/stack/internal/stack"
	"github.com/spf13/cobra"
)

func newStatusCmd(g *globalFlags) *cobra.Command {
	var withPR bool
	cmd := &cobra.Command{
		Use:     "status",
		Aliases: []string{"ls", "log"},
		Short:   "Show the stack tree",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			git := g.git(cmd)
			tree, err := stack.Load(git, g.trunk)
			if err != nil {
				return err
			}
			current, err := git.CurrentBranch()
			if err != nil {
				return err
			}
			prInfo := map[string]string{}
			if withPR {
				prInfo = fetchPRInfo(g, cmd, tree)
			}
			cmd.Print(renderStatus(git, tree, current, prInfo))
			return nil
		},
	}
	cmd.Flags().BoolVar(&withPR, "pr", false, "fetch PR number/state for each branch (requires gh, hits the network)")
	return cmd
}

// fetchPRInfo best-effort looks up the PR for each non-trunk branch. Errors
// (offline, no gh auth, no PR) leave a branch without an entry, shown as "-".
func fetchPRInfo(g *globalFlags, cmd *cobra.Command, tree *stack.Tree) map[string]string {
	gh := g.gh(cmd)
	info := map[string]string{}
	for _, br := range tree.Descendants(tree.Trunk) {
		if pr, found, err := gh.PRView(br); err == nil && found {
			info[br] = fmt.Sprintf("PR #%d (%s)", pr.Number, pr.State)
		}
	}
	return info
}

// renderStatus draws the stack as an indented tree from trunk down. prInfo maps
// a branch to its PR column text; absent entries render as "PR -".
func renderStatus(git *gitx.Git, t *stack.Tree, current string, prInfo map[string]string) string {
	var b strings.Builder
	var walk func(branch string, depth int)
	walk = func(branch string, depth int) {
		marker := "  "
		if branch == current {
			marker = "* "
		}
		line := marker + strings.Repeat("  ", depth) + branch
		if branch != t.Trunk {
			if ahead, behind, err := git.AheadBehind(branch, t.Parent(branch)); err == nil {
				line += fmt.Sprintf("  (+%d/-%d)", ahead, behind)
			}
			if pr := prInfo[branch]; pr != "" {
				line += "  " + pr
			} else {
				line += "  PR -"
			}
		}
		b.WriteString(line + "\n")
		for _, c := range t.ChildrenOf(branch) {
			walk(c, depth+1)
		}
	}
	walk(t.Trunk, 0)

	if len(t.Orphans) > 0 {
		b.WriteString("\nuntracked (no path to trunk):\n")
		for _, o := range t.Orphans {
			b.WriteString("  " + o + "\n")
		}
	}
	return b.String()
}
