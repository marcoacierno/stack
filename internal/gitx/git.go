// Package gitx is a thin wrapper over the git subprocess. It is the only place
// in the codebase that executes git, so the rest of the code stays mockable and
// --dry-run / --verbose are honored in one spot.
package gitx

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Git runs git commands in a working directory.
type Git struct {
	Dir     string    // working dir for git; empty means the current directory
	DryRun  bool      // skip mutating commands, logging them instead
	Verbose bool      // echo each git command before running
	Log     io.Writer // destination for verbose/dry-run lines; defaults to stderr
}

func (g *Git) logw() io.Writer {
	if g.Log != nil {
		return g.Log
	}
	return os.Stderr
}

// exec runs git with args and returns trimmed stdout, trimmed stderr, and error.
func (g *Git) exec(args ...string) (string, string, error) {
	if g.Verbose {
		fmt.Fprintln(g.logw(), "+ git", strings.Join(args, " "))
	}
	c := exec.Command("git", args...)
	c.Dir = g.Dir
	// Never let git open an interactive editor (e.g. during rebase).
	c.Env = append(os.Environ(), "GIT_EDITOR=true", "GIT_SEQUENCE_EDITOR=true")
	var out, errb bytes.Buffer
	c.Stdout, c.Stderr = &out, &errb
	err := c.Run()
	return strings.TrimSpace(out.String()), strings.TrimSpace(errb.String()), err
}

// read runs a git command expected to succeed and returns its stdout.
func (g *Git) read(args ...string) (string, error) {
	out, errs, err := g.exec(args...)
	if err != nil {
		return "", fmt.Errorf("git %s: %w: %s", args[0], err, errs)
	}
	return out, nil
}

// mutate runs a state-changing git command, honoring DryRun.
func (g *Git) mutate(args ...string) error {
	if g.DryRun {
		fmt.Fprintln(g.logw(), "[dry-run] git", strings.Join(args, " "))
		return nil
	}
	_, errs, err := g.exec(args...)
	if err != nil {
		return fmt.Errorf("git %s: %w: %s", args[0], err, errs)
	}
	return nil
}

// isExitCode reports whether err is an exit with the given code.
func isExitCode(err error, code int) bool {
	var ee *exec.ExitError
	return errors.As(err, &ee) && ee.ExitCode() == code
}

// CurrentBranch returns the name of the checked-out branch.
func (g *Git) CurrentBranch() (string, error) {
	return g.read("rev-parse", "--abbrev-ref", "HEAD")
}

// BranchExists reports whether a local branch with the given name exists.
func (g *Git) BranchExists(name string) (bool, error) {
	_, _, err := g.exec("rev-parse", "--verify", "--quiet", "refs/heads/"+name)
	if err == nil {
		return true, nil
	}
	if isExitCode(err, 1) {
		return false, nil
	}
	return false, fmt.Errorf("checking branch %q: %w", name, err)
}

// CreateAndCheckout creates a new branch off the current HEAD and checks it out.
func (g *Git) CreateAndCheckout(name string) error {
	return g.mutate("switch", "-c", name)
}

// Checkout switches to an existing branch.
func (g *Git) Checkout(name string) error {
	return g.mutate("switch", name)
}

// ConfigGet returns the value of a git config key, or "" if it is unset.
func (g *Git) ConfigGet(key string) (string, error) {
	out, _, err := g.exec("config", "--get", key)
	if err == nil {
		return out, nil
	}
	if isExitCode(err, 1) {
		return "", nil // key not present
	}
	return "", fmt.Errorf("git config --get %s: %w", key, err)
}

// ConfigSet sets a git config key to a value.
func (g *Git) ConfigSet(key, value string) error {
	return g.mutate("config", key, value)
}

// ListBranches returns all local branch names.
func (g *Git) ListBranches() ([]string, error) {
	out, err := g.read("for-each-ref", "--format=%(refname:short)", "refs/heads/")
	if err != nil {
		return nil, err
	}
	if out == "" {
		return nil, nil
	}
	return strings.Split(out, "\n"), nil
}

// OriginHead returns the default branch tracked by refs/remotes/origin/HEAD
// (e.g. "main"), or "" if it is not set.
func (g *Git) OriginHead() (string, error) {
	out, _, err := g.exec("symbolic-ref", "--short", "refs/remotes/origin/HEAD")
	if err != nil {
		if isExitCode(err, 1) || isExitCode(err, 128) {
			return "", nil // origin/HEAD not set
		}
		return "", fmt.Errorf("reading origin/HEAD: %w", err)
	}
	return strings.TrimPrefix(out, "origin/"), nil
}

// RemoteBranchExists reports whether origin already has the named branch.
func (g *Git) RemoteBranchExists(branch string) (bool, error) {
	out, errs, err := g.exec("ls-remote", "--heads", "origin", branch)
	if err != nil {
		return false, fmt.Errorf("git ls-remote origin %s: %w: %s", branch, err, errs)
	}
	return out != "", nil
}

// PushForceWithLease pushes branch to origin with --force-with-lease, setting
// upstream. It never falls back to a bare --force.
func (g *Git) PushForceWithLease(branch string) error {
	return g.mutate("push", "--force-with-lease", "-u", "origin", branch)
}

// CommitSubject returns the subject line of branch's latest commit.
func (g *Git) CommitSubject(branch string) (string, error) {
	return g.read("log", "-1", "--format=%s", branch)
}

// AheadBehind returns how many commits branch is ahead of and behind base.
func (g *Git) AheadBehind(branch, base string) (ahead, behind int, err error) {
	out, err := g.read("rev-list", "--left-right", "--count", base+"..."+branch)
	if err != nil {
		return 0, 0, err
	}
	if _, err := fmt.Sscanf(out, "%d\t%d", &behind, &ahead); err != nil {
		// fall back to space separator
		if _, err2 := fmt.Sscanf(out, "%d %d", &behind, &ahead); err2 != nil {
			return 0, 0, fmt.Errorf("parsing rev-list count %q: %w", out, err)
		}
	}
	return ahead, behind, nil
}

// RevParse resolves a ref to its commit SHA.
func (g *Git) RevParse(ref string) (string, error) {
	return g.read("rev-parse", ref)
}

// Fetch updates remote-tracking refs from origin.
func (g *Git) Fetch() error {
	return g.mutate("fetch", "--prune", "origin")
}

// CommitsContainedIn reports whether branch is fully contained in base (i.e.
// branch's tip is an ancestor of base).
func (g *Git) CommitsContainedIn(branch, base string) (bool, error) {
	_, _, err := g.exec("merge-base", "--is-ancestor", branch, base)
	if err == nil {
		return true, nil
	}
	if isExitCode(err, 1) {
		return false, nil
	}
	return false, fmt.Errorf("merge-base --is-ancestor %s %s: %w", branch, base, err)
}

// RebaseOnto replays branch's commits (those after upstream) onto newBase.
func (g *Git) RebaseOnto(newBase, upstream, branch string) error {
	return g.mutate("rebase", "--onto", newBase, upstream, branch)
}

// GitDir returns the absolute path to the repository's .git directory.
func (g *Git) GitDir() (string, error) {
	dir, err := g.read("rev-parse", "--git-dir")
	if err != nil {
		return "", err
	}
	if !filepath.IsAbs(dir) {
		dir = filepath.Join(g.Dir, dir)
	}
	return dir, nil
}

// RebaseInProgress reports whether a rebase is currently underway.
func (g *Git) RebaseInProgress() (bool, error) {
	gitDir, err := g.GitDir()
	if err != nil {
		return false, err
	}
	for _, d := range []string{"rebase-merge", "rebase-apply"} {
		if _, err := os.Stat(filepath.Join(gitDir, d)); err == nil {
			return true, nil
		}
	}
	return false, nil
}

// RebaseContinue resumes an in-progress rebase after conflict resolution.
func (g *Git) RebaseContinue() error {
	return g.mutate("rebase", "--continue")
}

// RebaseAbort aborts an in-progress rebase.
func (g *Git) RebaseAbort() error {
	return g.mutate("rebase", "--abort")
}

// UpdateRef points ref at target (used to fast-forward local trunk to origin).
func (g *Git) UpdateRef(ref, target string) error {
	return g.mutate("update-ref", ref, target)
}

// ConfigUnset removes a git config key. A missing key is not an error.
func (g *Git) ConfigUnset(key string) error {
	if g.DryRun {
		fmt.Fprintln(g.logw(), "[dry-run] git config --unset", key)
		return nil
	}
	_, errs, err := g.exec("config", "--unset", key)
	if err == nil || isExitCode(err, 5) { // exit 5 = key did not exist
		return nil
	}
	return fmt.Errorf("git config --unset %s: %w: %s", key, err, errs)
}
