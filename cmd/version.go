package cmd

import "github.com/spf13/cobra"

// Version is the CLI version, overridable at build time via -ldflags.
var Version = "0.1.0-dev"

func newVersionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print the version",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cmd.Println("stack version " + Version)
			return nil
		},
	}
}
