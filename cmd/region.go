package cmd

import (
	"errors"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/theopslabs/aws-profile-switcher/internal/aws"
	"github.com/theopslabs/aws-profile-switcher/internal/shell"
	"github.com/theopslabs/aws-profile-switcher/internal/tui"
)

func newRegionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "region [region]",
		Short: "Set AWS_REGION (interactive picker if no region given)",
		Args:  cobra.MaximumNArgs(1),
		ValidArgsFunction: func(_ *cobra.Command, args []string, _ string) ([]string, cobra.ShellCompDirective) {
			if len(args) > 0 {
				return nil, cobra.ShellCompDirectiveNoFileComp
			}
			out := make([]string, len(aws.Regions))
			for i, r := range aws.Regions {
				out[i] = r.Code + "\t" + r.Name
			}
			return out, cobra.ShellCompDirectiveNoFileComp
		},
		RunE: func(c *cobra.Command, args []string) error {
			var region string
			if len(args) == 1 {
				region = args[0]
			} else {
				current := currentRegion()
				items := make([]tui.Item, len(aws.Regions))
				for i, r := range aws.Regions {
					items[i] = tui.Item{Value: r.Code, Detail: r.Name, Keywords: r.Name, Active: r.Code == current}
				}
				var err error
				region, err = tui.Pick("AWS regions", items)
				if errors.Is(err, tui.ErrCancelled) {
					return nil
				}
				if err != nil {
					return err
				}
			}
			if !aws.ValidRegion(region) {
				return fmt.Errorf("invalid region %q", region)
			}
			sc := shell.NewScript(shell.Detect())
			sc.Export(envRegion, region)
			sc.Export(envDefaultRegion, region)
			if err := writeScript(c, sc); err != nil {
				return err
			}
			fmt.Fprintf(c.ErrOrStderr(), "✓ region set to %s\n", region)
			return nil
		},
	}
}
