package cmd

import (
	"fmt"

	"github.com/marcoacierno/stack/internal/stack"
	"github.com/spf13/cobra"
)

func newCreateCmd(g *globalFlags) *cobra.Command {
	return &cobra.Command{
		Use:   "create <name>",
		Short: "Create a branch stacked on the current branch",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]
			git := g.git(cmd)

			parent, err := git.CurrentBranch()
			if err != nil {
				return err
			}
			exists, err := git.BranchExists(name)
			if err != nil {
				return err
			}
			if exists {
				return fmt.Errorf("branch %q already exists", name)
			}
			if err := git.CreateAndCheckout(name); err != nil {
				return err
			}
			if err := stack.SetParent(git, name, parent); err != nil {
				return err
			}
			cmd.Printf("created %s on top of %s\n", name, parent)
			return nil
		},
	}
}
