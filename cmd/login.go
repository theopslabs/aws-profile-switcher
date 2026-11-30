package cmd

import (
	"errors"
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/theopslabs/aws-profile-switcher/internal/aws"
	"github.com/theopslabs/aws-profile-switcher/internal/profile"
)

func newLoginCmd() *cobra.Command {
	return &cobra.Command{
		Use:               "login [profile]",
		Short:             "Force an AWS SSO login (default: the active profile)",
		Args:              cobra.MaximumNArgs(1),
		ValidArgsFunction: completeProfiles,
		RunE: func(c *cobra.Command, args []string) error {
			name := os.Getenv(envProfile)
			if len(args) == 1 {
				name = args[0]
			}
			if name == "" {
				return errors.New("no profile given and AWS_PROFILE is not set")
			}
			profiles, err := loadProfiles()
			if err != nil {
				return err
			}
			if _, ok := profile.Find(profiles, name); !ok {
				return fmt.Errorf("profile %q not found", name)
			}
			root, ok := profile.SSORoot(profiles, name)
			if !ok {
				return fmt.Errorf("profile %q does not use AWS SSO", name)
			}
			if err := aws.SSOLogin(c.Context(), root.Name, c.ErrOrStderr()); err != nil {
				return err
			}
			fmt.Fprintf(c.ErrOrStderr(), "✓ SSO login complete for %s\n", root.Name)
			return nil
		},
	}
}
