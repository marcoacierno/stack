package cmd

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/marcoacierno/stack/internal/gitx"
	"github.com/marcoacierno/stack/internal/stack"
	"github.com/spf13/cobra"
)

// restackStep is a single rebase, with its target and the base tip captured
// before any rebasing so a child replays exactly its own commits.
type restackStep struct {
	Branch  string `json:"branch"`
	Target  string `json:"target"`
	OldBase string `json:"oldBase"`
}

// restackState is persisted under .git when a restack stops on a conflict, so
// --continue can resume the remaining steps with their original bases instead of
// re-deriving them (which would be wrong once lower branches have moved).
type restackState struct {
	Current   string        `json:"current"`
	Remaining []restackStep `json:"remaining"`
	Drop      []string      `json:"drop,omitempty"`
}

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

	statePath, err := restackStatePath(git)
	if err != nil {
		return err
	}

	if abort {
		if ip, _ := git.RebaseInProgress(); ip {
			if err := git.RebaseAbort(); err != nil {
				return err
			}
		}
		_ = os.Remove(statePath)
		cmd.Println("restack aborted")
		return nil
	}

	if cont {
		return continueRestack(cmd, git, statePath)
	}

	if ip, err := git.RebaseInProgress(); err == nil && ip {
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

	// Merge-sync (best-effort): reparent children of merged branches onto trunk
	// and drop the merged branches' metadata. If gh can't be queried, skip it
	// rather than blocking the rebase.
	merged := map[string]bool{}
	for _, b := range tree.Descendants(tree.Trunk) {
		pr, found, err := gh.PRView(b)
		if err != nil {
			fmt.Fprintln(cmd.ErrOrStderr(), "warning: skipping merge detection:", err)
			merged = map[string]bool{}
			break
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

	// Fast-forward local trunk to origin so bottom branches rebase onto the
	// latest trunk, but only when it is a clean fast-forward.
	if ff, _ := git.CommitsContainedIn(tree.Trunk, "origin/"+tree.Trunk); ff {
		if err := git.UpdateRef("refs/heads/"+tree.Trunk, "origin/"+tree.Trunk); err != nil {
			return err
		}
	}

	// Capture every base tip up front, before anything moves.
	rsteps := make([]restackStep, 0, len(steps))
	for _, s := range steps {
		tip, err := git.RevParse(s.Parent)
		if err != nil {
			return err
		}
		rsteps = append(rsteps, restackStep{
			Branch:  s.Branch,
			Target:  rebaseTarget(tree, s.Parent),
			OldBase: tip,
		})
	}

	return executeSteps(cmd, git, rsteps, current, sync.Drop, statePath)
}

// continueRestack finishes the in-progress rebase, then resumes the remaining
// steps from persisted state without re-planning.
func continueRestack(cmd *cobra.Command, git *gitx.Git, statePath string) error {
	if ip, _ := git.RebaseInProgress(); ip {
		if err := git.RebaseContinue(); err != nil {
			if ip2, _ := git.RebaseInProgress(); ip2 {
				cmd.Println("conflicts remain; resolve them, `git add`, then run `stack restack --continue`")
				return exitError{3, errors.New("rebase still in progress")}
			}
			return err
		}
	}

	st, err := loadRestackState(statePath)
	if err != nil {
		return err
	}
	if st == nil {
		cmd.Println("nothing to continue")
		return nil
	}
	return executeSteps(cmd, git, st.Remaining, st.Current, st.Drop, statePath)
}

// executeSteps rebases each step in order. On a conflict it persists the
// remaining steps and stops with exit code 3; on success it clears the state,
// restores the original branch, and reports.
func executeSteps(cmd *cobra.Command, git *gitx.Git, steps []restackStep, current string, drop []string, statePath string) error {
	for i, s := range steps {
		if err := git.RebaseOnto(s.Target, s.OldBase, s.Branch); err != nil {
			if ip, _ := git.RebaseInProgress(); ip {
				if err := saveRestackState(statePath, restackState{
					Current:   current,
					Remaining: steps[i+1:],
					Drop:      drop,
				}); err != nil {
					return err
				}
				cmd.Printf("conflict while rebasing %s onto %s\n", s.Branch, s.Target)
				cmd.Println("resolve the conflicts, `git add` them, then run `stack restack --continue` (or `--abort`)")
				return exitError{3, errors.New("rebase stopped on conflicts")}
			}
			return err
		}
	}

	_ = os.Remove(statePath)
	if current != "" {
		if ok, _ := git.BranchExists(current); ok {
			if err := git.Checkout(current); err != nil {
				return err
			}
		}
	}

	if len(steps) == 0 {
		cmd.Println("restack complete")
	} else {
		cmd.Println("restacked:")
		for _, s := range steps {
			cmd.Printf("  %s onto %s\n", s.Branch, s.Target)
		}
	}
	if len(drop) > 0 {
		cmd.Printf("merged (now safe to delete): %v\n", drop)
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

func restackStatePath(git *gitx.Git) (string, error) {
	dir, err := git.GitDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "stack-restack.json"), nil
}

func saveRestackState(path string, st restackState) error {
	b, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o644)
}

func loadRestackState(path string) (*restackState, error) {
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var st restackState
	if err := json.Unmarshal(b, &st); err != nil {
		return nil, err
	}
	return &st, nil
}
