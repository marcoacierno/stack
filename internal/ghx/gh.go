// Package ghx is a thin wrapper over the gh CLI. Like gitx, it is the only place
// that shells out to gh, so the rest of the code stays mockable and reuses the
// user's existing gh authentication.
package ghx

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
)

// GH runs gh commands.
type GH struct {
	DryRun  bool
	Verbose bool
	Log     io.Writer
}

// PR is the minimal set of pull-request fields the tool needs.
type PR struct {
	Number      int    `json:"number"`
	State       string `json:"state"` // OPEN, CLOSED, MERGED
	BaseRefName string `json:"baseRefName"`
	Body        string `json:"body"`
	URL         string `json:"url"`
}

func (g *GH) logw() io.Writer {
	if g.Log != nil {
		return g.Log
	}
	return os.Stderr
}

func (g *GH) exec(args ...string) (string, string, error) {
	if g.Verbose {
		fmt.Fprintln(g.logw(), "+ gh", strings.Join(args, " "))
	}
	c := exec.Command("gh", args...)
	var out, errb bytes.Buffer
	c.Stdout, c.Stderr = &out, &errb
	err := c.Run()
	return strings.TrimSpace(out.String()), strings.TrimSpace(errb.String()), err
}

func parsePR(data []byte) (PR, error) {
	var pr PR
	if err := json.Unmarshal(data, &pr); err != nil {
		return PR{}, fmt.Errorf("parsing gh pr json: %w", err)
	}
	return pr, nil
}

const prFields = "number,state,baseRefName,body,url"

// PRView returns the PR for a branch. found is false when no PR exists.
func (g *GH) PRView(branch string) (pr PR, found bool, err error) {
	out, errs, err := g.exec("pr", "view", branch, "--json", prFields)
	if err != nil {
		if strings.Contains(errs, "no pull requests found") || strings.Contains(errs, "no open pull requests") {
			return PR{}, false, nil
		}
		return PR{}, false, fmt.Errorf("gh pr view %s: %w: %s", branch, err, errs)
	}
	pr, err = parsePR([]byte(out))
	if err != nil {
		return PR{}, false, err
	}
	return pr, true, nil
}

// PRCreate opens a new PR and returns its URL.
func (g *GH) PRCreate(head, base, title, body string, draft bool) (string, error) {
	args := []string{"pr", "create", "--head", head, "--base", base, "--title", title, "--body", body}
	if draft {
		args = append(args, "--draft")
	}
	if g.DryRun {
		fmt.Fprintln(g.logw(), "[dry-run] gh", strings.Join(args, " "))
		return "", nil
	}
	out, errs, err := g.exec(args...)
	if err != nil {
		return "", fmt.Errorf("gh pr create: %w: %s", err, errs)
	}
	return out, nil
}

// PREditBase changes a PR's base branch.
func (g *GH) PREditBase(branch, base string) error {
	return g.mutate("pr", "edit", branch, "--base", base)
}

// PREditBody rewrites a PR's description.
func (g *GH) PREditBody(branch, body string) error {
	return g.mutate("pr", "edit", branch, "--body", body)
}

func (g *GH) mutate(args ...string) error {
	if g.DryRun {
		fmt.Fprintln(g.logw(), "[dry-run] gh", strings.Join(args, " "))
		return nil
	}
	_, errs, err := g.exec(args...)
	if err != nil {
		return fmt.Errorf("gh %s: %w: %s", strings.Join(args[:2], " "), err, errs)
	}
	return nil
}
