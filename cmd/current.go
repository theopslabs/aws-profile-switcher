package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/theopslabs/aws-profile-switcher/internal/aws"
)

func newCurrentCmd() *cobra.Command {
	var noVerify bool
	c := &cobra.Command{
		Use:     "current",
		Aliases: []string{"whoami"},
		Short:   "Show the active profile, region and caller identity",
		Args:    cobra.NoArgs,
		RunE: func(c *cobra.Command, _ []string) error {
			out := c.OutOrStdout()
			name := os.Getenv(envProfile)
			region := currentRegion()

			fmt.Fprintf(out, "Profile: %s\n", orElse(name, "(not set — default credential chain)"))
			fmt.Fprintf(out, "Region:  %s\n", orElse(region, "(not set)"))
			if noVerify {
				return nil
			}
			id, err := aws.CallerIdentity(c.Context(), name, region)
			if err != nil {
				return err
			}
			fmt.Fprintf(out, "Account: %s\n", id.Account)
			fmt.Fprintf(out, "ARN:     %s\n", id.ARN)
			return nil
		},
	}
	c.Flags().BoolVar(&noVerify, "no-verify", false, "don't call STS; only show environment values")
	return c
}

func currentRegion() string {
	if r := os.Getenv(envRegion); r != "" {
		return r
	}
	return os.Getenv(envDefaultRegion)
}

func orElse(s, fallback string) string {
	if s == "" {
		return fallback
	}
	return s
}
