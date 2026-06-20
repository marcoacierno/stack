package cmd

import (
	"errors"
	"fmt"

	"github.com/marcoacierno/stack/internal/stack"
	"github.com/spf13/cobra"
)

func newRestackCmd(g *globalFlags) *cobra.Command {
	var yes, cont, abort bool
	cmd := &cobra.Command{
		Use:     "restack",
		Aliases: []string{"sync"},
		Short:   "Rebase the stack onto its updated bases and reparent merged branches",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runRestack(cmd, g, yes, cont, abort)
		},
	}
	cmd.Flags().BoolVar(&yes, "yes", false, "skip confirmation when rewriting multiple branches")
	cmd.Flags().BoolVar(&cont, "continue", false, "resume after resolving a rebase conflict")
	cmd.Flags().BoolVar(&abort, "abort", false, "abort an in-progress restack")
	return cmd
}

func runRestack(cmd *cobra.Command, g *globalFlags, yes, cont, abort bool) error {
	git := g.git(cmd)
	gh := g.gh(cmd)

	if abort {
		if err := git.RebaseAbort(); err != nil {
			return err
		}
		cmd.Println("restack aborted")
		return nil
	}

	if cont {
		if err := git.RebaseContinue(); err != nil {
			if ip, _ := git.RebaseInProgress(); ip {
				cmd.Println("conflicts remain; resolve them, `git add`, then run `stack restack --continue`")
				return exitError{3, errors.New("rebase still in progress")}
			}
			return err
		}
		// Resolved: fall through and run a fresh pass to finish the rest. Already
		// rebased branches replay as no-ops, so this is safe to repeat.
	} else if ip, err := git.RebaseInProgress(); err == nil && ip {
		return fmt.Errorf("a rebase is in progress; run `stack restack --continue` or `--abort`")
	}

	if err := git.Fetch(); err != nil {
		return err
	}

	tree, err := stack.Load(git, g.trunk)
	if err != nil {
		return err
	}
	current, err := git.CurrentBranch()
	if err != nil {
		return err
	}

	// Merge-sync: reparent children of merged branches onto trunk and drop the
	// merged branches' metadata (the branches themselves are left for the user).
	merged := map[string]bool{}
	for _, b := range tree.Descendants(tree.Trunk) {
		pr, found, err := gh.PRView(b)
		if err != nil {
			return err
		}
		if found && pr.State == "MERGED" {
			merged[b] = true
		}
	}
	sync := tree.MergeSync(merged)
	if !g.dryRun && (len(sync.Reparent) > 0 || len(sync.Drop) > 0) {
		for b, np := range sync.Reparent {
			if err := stack.SetParent(git, b, np); err != nil {
				return err
			}
		}
		for _, b := range sync.Drop {
			if err := stack.UnsetParent(git, b); err != nil {
				return err
			}
		}
		if tree, err = stack.Load(git, g.trunk); err != nil {
			return err
		}
	}

	steps := tree.RebasePlan()
	if len(steps) == 0 {
		cmd.Println("nothing to restack")
		return nil
	}

	if g.dryRun {
		cmd.Println("Plan:")
		for _, s := range steps {
			cmd.Printf("  rebase %s onto %s\n", s.Branch, rebaseTarget(tree, s.Parent))
		}
		if len(sync.Drop) > 0 {
			cmd.Printf("  merged, would drop metadata: %v\n", sync.Drop)
		}
		cmd.Println("dry-run: no changes made")
		return nil
	}

	if len(steps) > 1 && !yes {
		if !confirm(cmd, fmt.Sprintf("Rebase %d branches?", len(steps))) {
			return fmt.Errorf("aborted")
		}
	}

	// Fast-forward local trunk to origin so the bottom branches rebase onto the
	// latest trunk, but only when it is a clean fast-forward.
	if ff, _ := git.CommitsContainedIn(tree.Trunk, "origin/"+tree.Trunk); ff {
		if err := git.UpdateRef("refs/heads/"+tree.Trunk, "origin/"+tree.Trunk); err != nil {
			return err
		}
	}

	// Capture each branch's current base tip before anything moves, so a child
	// replays exactly its own commits onto its rebased parent.
	oldBase := map[string]string{}
	for _, s := range steps {
		tip, err := git.RevParse(s.Parent)
		if err != nil {
			return err
		}
		oldBase[s.Branch] = tip
	}

	for _, s := range steps {
		target := rebaseTarget(tree, s.Parent)
		if err := git.RebaseOnto(target, oldBase[s.Branch], s.Branch); err != nil {
			if ip, _ := git.RebaseInProgress(); ip {
				cmd.Printf("conflict while rebasing %s onto %s\n", s.Branch, target)
				cmd.Println("resolve the conflicts, `git add` them, then run `stack restack --continue` (or `--abort`)")
				return exitError{3, errors.New("rebase stopped on conflicts")}
			}
			return err
		}
	}

	if ok, _ := git.BranchExists(current); ok {
		if err := git.Checkout(current); err != nil {
			return err
		}
	}

	cmd.Println("restacked:")
	for _, s := range steps {
		cmd.Printf("  %s onto %s\n", s.Branch, s.Parent)
	}
	if len(sync.Drop) > 0 {
		cmd.Printf("merged (now safe to delete): %v\n", sync.Drop)
	}
	return nil
}

// rebaseTarget resolves what a branch rebases onto: the updated remote trunk for
// bottom branches, or the (already-rebased) local parent for the rest.
func rebaseTarget(t *stack.Tree, parent string) string {
	if parent == t.Trunk {
		return "origin/" + t.Trunk
	}
	return parent
}
