package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/theopslabs/aws-profile-switcher/internal/shell"
)

func newUnsetCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "unset",
		Aliases: []string{"clear"},
		Short:   "Unset AWS_PROFILE, AWS_REGION and AWS_DEFAULT_REGION",
		Args:    cobra.NoArgs,
		RunE: func(c *cobra.Command, _ []string) error {
			sc := shell.NewScript(shell.Detect())
			sc.Unset(envProfile)
			sc.Unset(envRegion)
			sc.Unset(envDefaultRegion)
			if err := writeScript(c, sc); err != nil {
				return err
			}
			fmt.Fprintln(c.ErrOrStderr(), "✓ AWS profile and region unset")
			return nil
		},
	}
}
