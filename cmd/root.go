// Package cmd contains the cobra command tree. Commands stay thin: they parse
// flags and delegate to the internal packages.
package cmd

import (
	"context"
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

// BuildInfo is injected from main via ldflags.
type BuildInfo struct {
	Version string
	Commit  string
	Date    string
}

// Execute runs the CLI and returns the process exit code.
func Execute(info BuildInfo) int {
	root := newRootCmd(info)
	if err := root.ExecuteContext(context.Background()); err != nil {
		fmt.Fprintln(os.Stderr, "awsp:", err)
		return 1
	}
	return 0
}

func newRootCmd(info BuildInfo) *cobra.Command {
	var o switchOpts
	root := &cobra.Command{
		Use:   "awsp [profile]",
		Short: "Switch AWS profiles in your current shell",
		Long: `awsp switches AWS_PROFILE (and AWS_REGION) in your current shell.

Run without arguments to pick a profile interactively, or pass a profile name.
Requires the shell integration:  eval "$(awsp-bin init bash)"   (or zsh / fish)`,
		Example: `  awsp                 # interactive picker
  awsp prod-admin      # switch directly
  awsp dev -r eu-west-1
  awsp current         # show active profile and identity`,
		Args:              cobra.MaximumNArgs(1),
		ValidArgsFunction: completeProfiles,
		SilenceUsage:      true,
		SilenceErrors:     true,
		Version:           info.Version,
		RunE: func(c *cobra.Command, args []string) error {
			name := ""
			if len(args) == 1 {
				name = args[0]
			}
			return runSwitch(c, name, o)
		},
	}
	o.bind(root)
	root.SetVersionTemplate(versionString(info) + "\n")

	root.AddCommand(
		newUseCmd(),
		newDefaultCmd(),
		newListCmd(),
		newCurrentCmd(),
		newRegionCmd(),
		newLoginCmd(),
		newPromptCmd(),
		newUnsetCmd(),
		newInitCmd(),
		newVersionCmd(info),
	)
	return root
}

func newUseCmd() *cobra.Command {
	var o switchOpts
	c := &cobra.Command{
		Use:               "use <profile>",
		Short:             "Switch to a profile (useful if a profile shares a name with a command)",
		Args:              cobra.ExactArgs(1),
		ValidArgsFunction: completeProfiles,
		RunE: func(c *cobra.Command, args []string) error {
			return runSwitch(c, args[0], o)
		},
	}
	o.bind(c)
	return c
}

func newDefaultCmd() *cobra.Command {
	var o switchOpts
	c := &cobra.Command{
		Use:   "default [profile]",
		Short: "Switch to a profile and set it as [default] in AWS config/credentials",
		Long: `Switch to a profile and promote it to [default] in ~/.aws/config and ~/.aws/credentials.

When another profile is later set as default, the previous default is restored
to its original name. Any pre-existing untracked [default] is preserved as
default-original.`,
		Args:              cobra.MaximumNArgs(1),
		ValidArgsFunction: completeProfiles,
		RunE: func(c *cobra.Command, args []string) error {
			name := ""
			if len(args) == 1 {
				name = args[0]
			}
			o.setDefault = true
			return runSwitch(c, name, o)
		},
	}
	o.bindCommon(c)
	return c
}
