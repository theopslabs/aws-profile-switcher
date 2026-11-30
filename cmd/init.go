package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/theopslabs/aws-profile-switcher/internal/shell"
)

func newInitCmd() *cobra.Command {
	var (
		fn           string
		bin          string
		noCompletion bool
	)
	c := &cobra.Command{
		Use:   "init <bash|zsh|fish>",
		Short: "Print the shell integration to add to your shell rc file",
		Long: `Print the shell function that makes awsp change your current shell.

  bash  (~/.bashrc):                  eval "$(awsp-bin init bash)"
  zsh   (~/.zshrc):                   eval "$(awsp-bin init zsh)"
  fish  (~/.config/fish/config.fish): awsp-bin init fish | source`,
		Args:      cobra.ExactArgs(1),
		ValidArgs: []string{"bash", "zsh", "fish"},
		RunE: func(c *cobra.Command, args []string) error {
			sh, err := shell.Parse(args[0])
			if err != nil {
				return err
			}
			script, err := shell.Init(sh, fn, bin)
			if err != nil {
				return err
			}
			var b strings.Builder
			b.WriteString(script)
			if !noCompletion {
				b.WriteString(completionSnippet(sh, fn, bin))
			}
			_, err = fmt.Fprint(c.OutOrStdout(), b.String())
			return err
		},
	}
	c.Flags().StringVar(&fn, "name", "awsp", "name of the shell function to define")
	c.Flags().StringVar(&bin, "bin", "awsp-bin", "binary the function calls")
	c.Flags().BoolVar(&noCompletion, "no-completion", false, "don't set up tab completion")
	return c
}

// completionSnippet loads cobra's completion script. Cobra names it after the
// root command ("awsp"), so it attaches to the wrapper function directly;
// completion requests run through the wrapper, which passes stdout through.
// A custom --name is wired to the same completion function.
func completionSnippet(sh shell.Shell, fn, bin string) string {
	const cobraName = "awsp"
	switch sh {
	case shell.Bash:
		s := fmt.Sprintf("source <(command %s completion bash 2>/dev/null)\n", shell.QuotePOSIX(bin))
		if fn != cobraName {
			s += fmt.Sprintf("complete -o default -F __start_%s %s\n", cobraName, fn)
		}
		return s
	case shell.Zsh:
		s := fmt.Sprintf("if (( $+functions[compdef] )); then\n  source <(command %s completion zsh 2>/dev/null)\n", shell.QuotePOSIX(bin))
		if fn != cobraName {
			s += fmt.Sprintf("  compdef _%s %s\n", cobraName, fn)
		}
		return s + "fi\n"
	case shell.Fish:
		s := fmt.Sprintf("%s completion fish 2>/dev/null | source\n", shell.QuoteFish(bin))
		if fn != cobraName {
			s += fmt.Sprintf("complete -c %s -w %s\n", fn, cobraName)
		}
		return s
	}
	return ""
}
