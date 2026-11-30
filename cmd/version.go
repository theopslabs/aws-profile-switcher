package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

func versionString(info BuildInfo) string {
	return fmt.Sprintf("awsp %s (commit %s, built %s)", info.Version, info.Commit, info.Date)
}

func newVersionCmd(info BuildInfo) *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print version information",
		Args:  cobra.NoArgs,
		Run: func(c *cobra.Command, _ []string) {
			fmt.Fprintln(c.OutOrStdout(), versionString(info))
		},
	}
}
