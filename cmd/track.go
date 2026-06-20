package cmd

import (
	"fmt"

	"github.com/marcoacierno/stack/internal/stack"
	"github.com/spf13/cobra"
)

func newTrackCmd(g *globalFlags) *cobra.Command {
	var parent string
	cmd := &cobra.Command{
		Use:   "track",
		Short: "Adopt the current branch into a stack",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			git := g.git(cmd)
			current, err := git.CurrentBranch()
			if err != nil {
				return err
			}
			if parent == "" {
				parent, err = stack.DetectTrunk(git, g.trunk)
				if err != nil {
					return err
				}
			}
			if parent == current {
				return fmt.Errorf("%q cannot be its own parent", current)
			}
			if err := stack.SetParent(git, current, parent); err != nil {
				return err
			}
			cmd.Printf("tracking %s on top of %s\n", current, parent)
			return nil
		},
	}
	cmd.Flags().StringVar(&parent, "parent", "", "parent branch (default: trunk)")
	return cmd
}

func newUntrackCmd(g *globalFlags) *cobra.Command {
	return &cobra.Command{
		Use:   "untrack",
		Short: "Remove stack metadata from the current branch",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			git := g.git(cmd)
			current, err := git.CurrentBranch()
			if err != nil {
				return err
			}
			if err := stack.UnsetParent(git, current); err != nil {
				return err
			}
			cmd.Println("untracked " + current)
			return nil
		},
	}
}
