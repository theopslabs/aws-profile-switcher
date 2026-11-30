package cmd

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/theopslabs/aws-profile-switcher/internal/aws"
	"github.com/theopslabs/aws-profile-switcher/internal/profile"
	"github.com/theopslabs/aws-profile-switcher/internal/shell"
	"github.com/theopslabs/aws-profile-switcher/internal/tui"
)

// Env var names awsp manages.
const (
	envProfile       = "AWS_PROFILE"
	envRegion        = "AWS_REGION"
	envDefaultRegion = "AWS_DEFAULT_REGION"
)

// Static credentials in the environment take precedence over AWS_PROFILE, so a
// switch clears them; otherwise the "switched" profile would silently be ignored.
var staticCredVars = []string{"AWS_ACCESS_KEY_ID", "AWS_SECRET_ACCESS_KEY", "AWS_SESSION_TOKEN"}

// switchOpts are the flags shared by the root and `use` commands.
type switchOpts struct {
	region   string
	noVerify bool
	noLogin  bool
}

func (o *switchOpts) bind(c *cobra.Command) {
	c.Flags().StringVarP(&o.region, "region", "r", "", "override the region (default: the profile's region)")
	c.Flags().BoolVar(&o.noVerify, "no-verify", false, "skip the STS identity check (no network calls)")
	c.Flags().BoolVar(&o.noLogin, "no-login", false, "don't run `aws sso login` when the SSO token is missing or expired")
}

func loadProfiles() ([]profile.Profile, error) {
	paths, err := profile.DefaultPaths()
	if err != nil {
		return nil, err
	}
	profiles, err := profile.Load(paths)
	if err != nil {
		return nil, err
	}
	if len(profiles) == 0 {
		return nil, fmt.Errorf("no AWS profiles found in %s or %s", paths.Config, paths.Credentials)
	}
	return profiles, nil
}

// pickProfile opens the TUI. It returns tui.ErrCancelled if the user quits.
func pickProfile(profiles []profile.Profile) (string, error) {
	active := os.Getenv(envProfile)
	items := make([]tui.Item, len(profiles))
	for i, p := range profiles {
		detail := string(p.Type)
		if p.Region != "" {
			detail += " · " + p.Region
		}
		if p.SSOAccountID != "" {
			detail += " · " + p.SSOAccountID
		}
		items[i] = tui.Item{Value: p.Name, Detail: detail, Active: p.Name == active}
	}
	return tui.Pick("AWS profiles", items)
}

// runSwitch resolves name, logs in to SSO if needed, writes the eval script and
// optionally verifies the identity. Everything human-readable goes to stderr.
func runSwitch(c *cobra.Command, name string, o switchOpts) error {
	stderr := c.ErrOrStderr()
	profiles, err := loadProfiles()
	if err != nil {
		return err
	}

	if name == "" {
		name, err = pickProfile(profiles)
		if errors.Is(err, tui.ErrCancelled) {
			return nil // nothing written, environment unchanged
		}
		if err != nil {
			return err
		}
	}

	p, ok := profile.Find(profiles, name)
	if !ok {
		return fmt.Errorf("profile %q not found (run `awsp list` to see available profiles)", name)
	}

	region := o.region
	if region == "" {
		region = p.Region
	}
	if region != "" && !aws.ValidRegion(region) {
		return fmt.Errorf("invalid region %q", region)
	}

	if !o.noLogin {
		if err := ensureSSOLogin(c.Context(), profiles, p.Name, stderr); err != nil {
			return err
		}
	}

	sc := shell.NewScript(shell.Detect())
	sc.Export(envProfile, p.Name)
	if region != "" {
		sc.Export(envRegion, region)
		sc.Export(envDefaultRegion, region)
	} else {
		sc.Unset(envRegion)
		sc.Unset(envDefaultRegion)
	}
	var cleared []string
	for _, v := range staticCredVars {
		if os.Getenv(v) != "" {
			sc.Unset(v)
			cleared = append(cleared, v)
		}
	}
	if err := writeScript(c, sc); err != nil {
		return err
	}

	msg := "✓ switched to " + p.Name
	if region != "" {
		msg += " (" + region + ")"
	}
	fmt.Fprintln(stderr, msg)
	if len(cleared) > 0 {
		fmt.Fprintf(stderr, "  cleared %s from the environment\n", strings.Join(cleared, ", "))
	}

	if !o.noVerify {
		printIdentity(c.Context(), stderr, p.Name, region)
	}
	return nil
}

// ensureSSOLogin runs `aws sso login` if name (or the profile it chains from)
// uses SSO and no valid token is cached.
func ensureSSOLogin(ctx context.Context, profiles []profile.Profile, name string, stderr io.Writer) error {
	root, ok := profile.SSORoot(profiles, name)
	if !ok {
		return nil
	}
	dir, err := aws.SSOCacheDir()
	if err != nil {
		return err
	}
	valid, err := aws.SSOTokenValid(dir, root, time.Now())
	if err != nil {
		return err
	}
	if valid {
		return nil
	}
	fmt.Fprintf(stderr, "SSO session for %q is missing or expired, logging in…\n", root.Name)
	return aws.SSOLogin(ctx, root.Name, stderr)
}

func printIdentity(ctx context.Context, w io.Writer, name, region string) {
	id, err := aws.CallerIdentity(ctx, name, region)
	if err != nil {
		fmt.Fprintf(w, "  ⚠ could not verify identity: %v\n", err)
		return
	}
	fmt.Fprintf(w, "  account %s  %s\n", id.Account, id.ARN)
}

// writeScript delivers sc and warns when shell integration isn't loaded, since
// then the output only takes effect if the user evals it themselves.
func writeScript(c *cobra.Command, sc *shell.Script) error {
	if os.Getenv(shell.EnvEvalFile) == "" && isTerminal(os.Stdout) {
		fmt.Fprintln(c.ErrOrStderr(), "awsp: shell integration is not loaded, so your shell was not changed.")
		fmt.Fprintln(c.ErrOrStderr(), `      add  eval "$(awsp-bin init bash)"  (or zsh/fish) to your shell rc file.`)
	}
	return sc.Write(c.OutOrStdout())
}

func isTerminal(f *os.File) bool {
	fi, err := f.Stat()
	return err == nil && fi.Mode()&os.ModeCharDevice != 0
}

// completeProfiles offers profile names for shell completion.
func completeProfiles(_ *cobra.Command, args []string, _ string) ([]string, cobra.ShellCompDirective) {
	if len(args) > 0 {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	profiles, err := loadProfiles()
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	names := make([]string, len(profiles))
	for i, p := range profiles {
		names[i] = p.Name + "\t" + string(p.Type)
	}
	return names, cobra.ShellCompDirectiveNoFileComp
}
