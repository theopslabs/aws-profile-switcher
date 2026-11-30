// Package shell is the only place that produces shell code for the wrapper to
// evaluate. All values are quoted here; callers must never hand-format shell code.
package shell

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Shell is a supported shell dialect.
type Shell string

const (
	Bash Shell = "bash"
	Zsh  Shell = "zsh"
	Fish Shell = "fish"
)

// EnvShell is set by the wrapper to tell the binary which dialect to emit.
const EnvShell = "AWSP_SHELL"

// EnvEvalFile is set by the wrapper to a temp file the binary writes its
// script to; the wrapper sources it after the binary exits successfully.
const EnvEvalFile = "AWSP_EVAL_FILE"

// Supported lists the shells accepted by Parse.
var Supported = []Shell{Bash, Zsh, Fish}

// Parse validates a shell name.
func Parse(s string) (Shell, error) {
	switch Shell(strings.ToLower(strings.TrimSpace(s))) {
	case Bash:
		return Bash, nil
	case Zsh:
		return Zsh, nil
	case Fish:
		return Fish, nil
	}
	return "", fmt.Errorf("unsupported shell %q (supported: bash, zsh, fish)", s)
}

// Detect returns the dialect from $AWSP_SHELL, falling back to $SHELL, then bash.
func Detect() Shell {
	for _, v := range []string{os.Getenv(EnvShell), filepath.Base(os.Getenv("SHELL"))} {
		if sh, err := Parse(v); err == nil {
			return sh
		}
	}
	return Bash
}

var validName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// Script accumulates environment changes for one shell dialect.
type Script struct {
	sh    Shell
	lines []string
}

// NewScript returns an empty script for sh.
func NewScript(sh Shell) *Script { return &Script{sh: sh} }

// Export sets name=value in the calling shell.
func (s *Script) Export(name, value string) {
	mustName(name)
	if s.sh == Fish {
		s.lines = append(s.lines, fmt.Sprintf("set -gx %s %s", name, QuoteFish(value)))
		return
	}
	s.lines = append(s.lines, fmt.Sprintf("export %s=%s", name, QuotePOSIX(value)))
}

// Unset removes name from the calling shell.
func (s *Script) Unset(name string) {
	mustName(name)
	if s.sh == Fish {
		s.lines = append(s.lines, fmt.Sprintf("set -e %s", name))
		return
	}
	s.lines = append(s.lines, fmt.Sprintf("unset %s", name))
}

// Empty reports whether the script has no statements.
func (s *Script) Empty() bool { return len(s.lines) == 0 }

// String renders the script, one statement per line.
func (s *Script) String() string {
	if len(s.lines) == 0 {
		return ""
	}
	return strings.Join(s.lines, "\n") + "\n"
}

// Write delivers the script to $AWSP_EVAL_FILE when the wrapper set it,
// otherwise to stdout (for manual `eval "$(awsp-bin ...)"`).
func (s *Script) Write(stdout io.Writer) error {
	if path := os.Getenv(EnvEvalFile); path != "" {
		if err := os.WriteFile(path, []byte(s.String()), 0o600); err != nil {
			return fmt.Errorf("write eval file: %w", err)
		}
		return nil
	}
	_, err := io.WriteString(stdout, s.String())
	return err
}

// QuotePOSIX single-quotes v for bash/zsh.
func QuotePOSIX(v string) string {
	return "'" + strings.ReplaceAll(v, "'", `'\''`) + "'"
}

// QuoteFish single-quotes v for fish, where only \ and ' are special inside quotes.
func QuoteFish(v string) string {
	v = strings.ReplaceAll(v, `\`, `\\`)
	v = strings.ReplaceAll(v, `'`, `\'`)
	return "'" + v + "'"
}

func mustName(name string) {
	if !validName.MatchString(name) {
		panic(fmt.Sprintf("shell: invalid variable name %q", name))
	}
}

// Init returns the wrapper function definition for sh. bin is the binary name
// the wrapper should call (normally "awsp-bin"); fn is the function name ("awsp").
func Init(sh Shell, fn, bin string) (string, error) {
	if !validName.MatchString(strings.ReplaceAll(fn, "-", "_")) {
		return "", fmt.Errorf("invalid function name %q", fn)
	}
	qbin := QuotePOSIX(bin)
	switch sh {
	case Bash, Zsh:
		return fmt.Sprintf(`# awsp shell integration (%[1]s)
%[2]s() {
  local __awsp_f __awsp_rc
  __awsp_f="$(mktemp "${TMPDIR:-/tmp}/awsp.XXXXXX")" || return 1
  %[4]s=%[1]s %[5]s="$__awsp_f" command %[3]s "$@"
  __awsp_rc=$?
  if [ "$__awsp_rc" -eq 0 ] && [ -s "$__awsp_f" ]; then
    . "$__awsp_f"
  fi
  rm -f "$__awsp_f"
  return "$__awsp_rc"
}
`, sh, fn, qbin, EnvShell, EnvEvalFile), nil
	case Fish:
		return fmt.Sprintf(`# awsp shell integration (fish)
function %[1]s --description 'Switch AWS profile'
    set -l __awsp_f (mktemp); or return 1
    env %[3]s=fish %[4]s=$__awsp_f %[2]s $argv
    set -l __awsp_rc $status
    if test $__awsp_rc -eq 0; and test -s $__awsp_f
        source $__awsp_f
    end
    rm -f $__awsp_f
    return $__awsp_rc
end
`, fn, QuoteFish(bin), EnvShell, EnvEvalFile), nil
	}
	return "", fmt.Errorf("unsupported shell %q", sh)
}
