package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

func newPromptCmd() *cobra.Command {
	var noRegion bool
	c := &cobra.Command{
		Use:   "prompt",
		Short: "Print profile@region for use in a shell prompt (env only, no I/O)",
		Long: `Print the active profile (and region) for a shell prompt, e.g. "prod@ap-southeast-1".
Prints nothing when AWS_PROFILE is unset. Reads only environment variables, so it is fast.`,
		Args: cobra.NoArgs,
		RunE: func(c *cobra.Command, _ []string) error {
			name := os.Getenv(envProfile)
			if name == "" {
				return nil
			}
			s := name
			if r := currentRegion(); r != "" && !noRegion {
				s += "@" + r
			}
			fmt.Fprintln(c.OutOrStdout(), s)
			return nil
		},
	}
	c.Flags().BoolVar(&noRegion, "no-region", false, "print only the profile name")
	return c
}
