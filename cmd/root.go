// Package cmd wires the stack CLI commands via cobra.
package cmd

import (
	"errors"
	"fmt"
	"os"

	"github.com/marcoacierno/stack/internal/ghx"
	"github.com/marcoacierno/stack/internal/gitx"
	"github.com/spf13/cobra"
)

// exitError carries a specific process exit code out of a command.
type exitError struct {
	code int
	err  error
}

func (e exitError) Error() string { return e.err.Error() }
func (e exitError) Code() int     { return e.code }

// globalFlags holds options available to every subcommand.
type globalFlags struct {
	trunk   string // override trunk branch detection
	verbose bool   // echo underlying git/gh commands
	dryRun  bool   // print actions without executing them
}

// git builds a gitx.Git in the current directory configured from global flags.
func (g *globalFlags) git(cmd *cobra.Command) *gitx.Git {
	return &gitx.Git{
		DryRun:  g.dryRun,
		Verbose: g.verbose,
		Log:     cmd.ErrOrStderr(),
	}
}

// gh builds a ghx.GH configured from global flags.
func (g *globalFlags) gh(cmd *cobra.Command) *ghx.GH {
	return &ghx.GH{
		DryRun:  g.dryRun,
		Verbose: g.verbose,
		Log:     cmd.ErrOrStderr(),
	}
}

// newRootCmd constructs the root command with global flags and all subcommands
// attached. It is a constructor (not a singleton) so tests can build isolated
// instances.
func newRootCmd() *cobra.Command {
	g := &globalFlags{}

	root := &cobra.Command{
		Use:           "stack",
		Short:         "Manage stacked GitHub pull requests",
		Long:          "stack is a CLI for creating, submitting, and restacking chains of dependent GitHub PRs.",
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	pf := root.PersistentFlags()
	pf.StringVar(&g.trunk, "trunk", "", "override trunk branch (default: detected from origin/HEAD)")
	pf.BoolVarP(&g.verbose, "verbose", "v", false, "echo the underlying git/gh commands")
	pf.BoolVar(&g.dryRun, "dry-run", false, "print actions without executing them")

	root.AddCommand(newVersionCmd())
	root.AddCommand(newCreateCmd(g))
	root.AddCommand(newStatusCmd(g))
	root.AddCommand(newSubmitCmd(g))
	root.AddCommand(newRestackCmd(g))
	root.AddCommand(newUpCmd(g))
	root.AddCommand(newDownCmd(g))
	root.AddCommand(newTrackCmd(g))
	root.AddCommand(newUntrackCmd(g))

	return root
}

// Execute runs the root command and exits non-zero on error.
func Execute() {
	root := newRootCmd()
	root.SetOut(os.Stdout) // command output to stdout; errors go to stderr below
	root.SetErr(os.Stderr)
	if err := root.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		code := 1
		var ec exitError
		if errors.As(err, &ec) {
			code = ec.code
		}
		os.Exit(code)
	}
}
