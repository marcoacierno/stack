package cmd

import (
	"fmt"
	"strings"

	"github.com/marcoacierno/stack/internal/gitx"
	"github.com/marcoacierno/stack/internal/stack"
	"github.com/spf13/cobra"
)

func newStatusCmd(g *globalFlags) *cobra.Command {
	return &cobra.Command{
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
			cmd.Print(renderStatus(git, tree, current))
			return nil
		},
	}
}

// renderStatus draws the stack as an indented tree from trunk down. The PR
// column is a placeholder ("-") until submit fills it in (T5).
func renderStatus(git *gitx.Git, t *stack.Tree, current string) string {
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
			line += "  PR -"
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
