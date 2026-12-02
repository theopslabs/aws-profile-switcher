package cmd

import (
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/spf13/cobra"
)

func newListCmd() *cobra.Command {
	var namesOnly bool
	c := &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "List available profiles",
		Args:    cobra.NoArgs,
		RunE: func(c *cobra.Command, _ []string) error {
			paths, profiles, err := loadProfilesWithPaths()
			if err != nil {
				return err
			}
			out := c.OutOrStdout()
			if namesOnly {
				for _, p := range profiles {
					fmt.Fprintln(out, p.Name)
				}
				return nil
			}
			active := os.Getenv(envProfile)
			defaultOrig := loadDefaultOriginal(paths)
			tw := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
			fmt.Fprintln(tw, "  PROFILE\tTYPE\tREGION\tACCOUNT / ROLE")
			for _, p := range profiles {
				mark := " "
				if p.Name == active {
					mark = "*"
				}
				displayName := p.Name
				if p.Name == "default" && defaultOrig != "" {
					displayName = fmt.Sprintf("default (was %s)", defaultOrig)
				}
				target := p.SSOAccountID
				if p.SSORoleName != "" {
					target += " / " + p.SSORoleName
				}
				if p.RoleARN != "" {
					target = p.RoleARN
				}
				fmt.Fprintf(tw, "%s %s\t%s\t%s\t%s\n", mark, displayName, p.Type, dash(p.Region), dash(target))
			}
			return tw.Flush()
		},
	}
	c.Flags().BoolVar(&namesOnly, "names", false, "print only profile names, one per line")
	return c
}

func dash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}
