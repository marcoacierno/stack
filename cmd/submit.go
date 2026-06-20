package cmd

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"

	"github.com/marcoacierno/stack/internal/ghx"
	"github.com/marcoacierno/stack/internal/prbody"
	"github.com/marcoacierno/stack/internal/stack"
	"github.com/spf13/cobra"
)

// branchPlan is the read-only assessment of what submit will do to one branch.
type branchPlan struct {
	branch       string
	base         string // the branch's parent (PR base)
	prFound      bool
	pr           ghx.PR
	remoteExists bool
}

func newSubmitCmd(g *globalFlags) *cobra.Command {
	var draft, yes bool
	cmd := &cobra.Command{
		Use:   "submit",
		Short: "Push the stack and open or update a GitHub PR per branch",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runSubmit(cmd, g, draft, yes)
		},
	}
	cmd.Flags().BoolVar(&draft, "draft", false, "open new PRs as drafts")
	cmd.Flags().BoolVar(&yes, "yes", false, "skip confirmation for force-pushes and PR edits")
	return cmd
}

func runSubmit(cmd *cobra.Command, g *globalFlags, draft, yes bool) error {
	git := g.git(cmd)
	gh := g.gh(cmd)

	tree, err := stack.Load(git, g.trunk)
	if err != nil {
		return err
	}
	current, err := git.CurrentBranch()
	if err != nil {
		return err
	}
	if current == tree.Trunk {
		return fmt.Errorf("on trunk (%s); check out a stacked branch first", tree.Trunk)
	}
	if tree.Parent(current) == "" {
		return fmt.Errorf("%q is not tracked; run `stack track` first", current)
	}
	order := tree.StackOrder(current)
	if len(order) == 0 {
		cmd.Println("nothing to submit: current branch is not part of a stack")
		return nil
	}

	// PLAN — read-only assessment so dry-run and the confirm prompt describe
	// the work before anything mutates.
	plans := make([]branchPlan, 0, len(order))
	var creates, forces, baseChanges, bodyEdits int
	for _, br := range order {
		base := tree.Parent(br)
		remote, err := git.RemoteBranchExists(br)
		if err != nil {
			return err
		}
		pr, found, err := gh.PRView(br)
		if err != nil {
			return err
		}
		plans = append(plans, branchPlan{br, base, found, pr, remote})
		switch {
		case !found:
			creates++
		default:
			bodyEdits++
			if pr.BaseRefName != base {
				baseChanges++
			}
		}
		if remote {
			forces++
		}
	}

	printPlan(cmd, plans)

	if g.dryRun {
		cmd.Println("dry-run: no changes made")
		return nil
	}

	// GATE — confirm only on genuine force-pushes or edits to existing PRs;
	// first-time create-pushes are not a force and need no confirmation.
	if (forces+baseChanges+bodyEdits) > 0 && !yes {
		if !confirm(cmd, "Proceed with the force-pushes and PR edits above?") {
			return fmt.Errorf("aborted")
		}
	}

	// EXECUTE pass 1 — push bottom-up, then create or re-base each PR.
	numbers := map[string]int{}
	urls := map[string]string{}
	bodies := map[string]string{}
	for _, p := range plans {
		if err := git.PushForceWithLease(p.branch); err != nil {
			return err
		}
		if !p.prFound {
			title, _ := git.CommitSubject(p.branch)
			if title == "" {
				title = p.branch
			}
			placeholder := prbody.Render(nil) // markers only, so pass 2 replaces in place
			url, err := gh.PRCreate(p.branch, p.base, title, placeholder, draft)
			if err != nil {
				return err
			}
			numbers[p.branch] = numberFromURL(url)
			urls[p.branch] = url
			bodies[p.branch] = placeholder
		} else {
			if p.pr.BaseRefName != p.base {
				if err := gh.PREditBase(p.branch, p.base); err != nil {
					return err
				}
			}
			numbers[p.branch] = p.pr.Number
			urls[p.branch] = p.pr.URL
			bodies[p.branch] = p.pr.Body
		}
	}

	// EXECUTE pass 2 — write the stack-nav block (now every PR number is known)
	// into each PR body, marking the body's own PR as current.
	topDown := reversed(order)
	for _, target := range order {
		entries := make([]prbody.Entry, 0, len(topDown))
		for _, br := range topDown {
			entries = append(entries, prbody.Entry{Branch: br, PR: numbers[br], Current: br == target})
		}
		block := prbody.Render(entries)
		if err := gh.PREditBody(target, prbody.Replace(bodies[target], block)); err != nil {
			return err
		}
	}

	cmd.Println("submitted:")
	for _, br := range order {
		cmd.Printf("  %s  ->  %s\n", br, urls[br])
	}
	return nil
}

func printPlan(cmd *cobra.Command, plans []branchPlan) {
	cmd.Println("Plan (bottom to top):")
	for _, p := range plans {
		action := "create PR"
		if p.prFound {
			action = fmt.Sprintf("update PR #%d", p.pr.Number)
			if p.pr.BaseRefName != p.base {
				action += fmt.Sprintf(" (base %s -> %s)", p.pr.BaseRefName, p.base)
			}
		}
		push := "push"
		if p.remoteExists {
			push = "force-push"
		}
		cmd.Printf("  %s: %s, %s onto %s\n", p.branch, push, action, p.base)
	}
}

func confirm(cmd *cobra.Command, prompt string) bool {
	cmd.Printf("%s [y/N] ", prompt)
	r := bufio.NewReader(cmd.InOrStdin())
	line, _ := r.ReadString('\n')
	line = strings.ToLower(strings.TrimSpace(line))
	return line == "y" || line == "yes"
}

func numberFromURL(u string) int {
	i := strings.LastIndex(u, "/")
	if i < 0 {
		return 0
	}
	n, _ := strconv.Atoi(u[i+1:])
	return n
}

func reversed(xs []string) []string {
	out := make([]string, len(xs))
	for i, x := range xs {
		out[len(xs)-1-i] = x
	}
	return out
}
