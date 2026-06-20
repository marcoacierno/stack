package cmd

import (
	"fmt"

	"github.com/marcoacierno/stack/internal/gitx"
	"github.com/marcoacierno/stack/internal/stack"
	"github.com/spf13/cobra"
)

func newUpCmd(g *globalFlags) *cobra.Command {
	return &cobra.Command{
		Use:   "up [child]",
		Short: "Check out the child branch in the stack",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			git := g.git(cmd)
			tree, err := stack.Load(git, g.trunk)
			if err != nil {
				return err
			}
			current, err := git.CurrentBranch()
			if err != nil {
				return err
			}
			children := tree.ChildrenOf(current)
			if len(children) == 0 {
				return fmt.Errorf("no child branch; %q is at the top of its stack", current)
			}

			if len(args) == 1 {
				target := args[0]
				if !contains(children, target) {
					return fmt.Errorf("%q is not a child of %q", target, current)
				}
				return checkoutAndReport(cmd, git, target)
			}
			if len(children) == 1 {
				return checkoutAndReport(cmd, git, children[0])
			}
			cmd.Printf("%q has multiple children; pick one with `stack up <child>`:\n", current)
			for _, c := range children {
				cmd.Println("  " + c)
			}
			return nil
		},
	}
}

func newDownCmd(g *globalFlags) *cobra.Command {
	return &cobra.Command{
		Use:   "down",
		Short: "Check out the parent branch in the stack",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			git := g.git(cmd)
			current, err := git.CurrentBranch()
			if err != nil {
				return err
			}
			parent, err := stack.GetParent(git, current)
			if err != nil {
				return err
			}
			if parent == "" {
				return fmt.Errorf("no parent; %q is at the base of the stack or untracked", current)
			}
			return checkoutAndReport(cmd, git, parent)
		},
	}
}

func checkoutAndReport(cmd *cobra.Command, git *gitx.Git, branch string) error {
	if err := git.Checkout(branch); err != nil {
		return err
	}
	cmd.Println("switched to " + branch)
	return nil
}

func contains(xs []string, s string) bool {
	for _, x := range xs {
		if x == s {
			return true
		}
	}
	return false
}
