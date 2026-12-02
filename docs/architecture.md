# Architecture

## The core problem

A program can't change its parent shell's environment. If `awsp-bin` set `AWS_PROFILE` itself, the change would be lost as soon as the process exited. So awsp has two parts:

1. **`awsp-bin`**, a normal Go binary. It does all the work: parsing profiles, the TUI, SSO and STS. It then writes the result as shell code (`export AWS_PROFILE='prod'`).
2. **`awsp`**, a small shell function installed by `awsp-bin init <shell>`. It runs the binary and then *sources* that shell code in the current shell.

```text
 awsp prod ──► shell function
                 │  f=$(mktemp)
                 │  AWSP_SHELL=bash AWSP_EVAL_FILE=$f awsp-bin prod
                 │      ├─ TUI / messages ──► terminal (stderr)
                 │      └─ shell code ─────► $f
                 │  [ exit 0 ] && . "$f"     ← runs in *your* shell
                 └─ rm -f "$f"
```

### Why a temp file instead of `eval "$(awsp-bin ...)"`

Capturing stdout would mean everything printed to stdout gets eval'd. Writing to a separate file has these benefits:

- `list`, `current`, `prompt` and `completion` print to stdout normally, and the wrapper passes them straight through.
- The TUI, SSO login and errors can never end up in the eval'd code.
- The file is only sourced if the binary exits 0 and the file isn't empty. A cancelled picker or an error leaves the shell unchanged.
- `mktemp` creates the file with `0600` permissions, and it's deleted straight away.

If `AWSP_EVAL_FILE` isn't set, the binary falls back to printing the shell code on stdout. That way `eval "$(awsp-bin prod)"` still works for scripts.

## Packages

| Package             | Responsibility                                                                 |
|---------------------|--------------------------------------------------------------------------------|
| `main`              | Entry point; holds version/commit/date set via `-ldflags`                      |
| `cmd`               | Cobra commands. Kept thin: flags → internal packages → output              |
| `internal/profile`  | Load and merge `config` and `credentials` (INI); detect type; follow the `source_profile` chain; swap `[default]` when `--default` is requested |
| `internal/shell`    | **Only** place that generates shell code: quoting, `export`/`unset`/`set -gx`, wrapper scripts |
| `internal/aws`      | STS `GetCallerIdentity` (5 s timeout), SSO cache check, `aws sso login`, region list |
| `internal/tui`      | Bubble Tea picker drawn on stderr in the alternate screen                      |

## Switch flow

```text
runSwitch(name)
  ├─ profile.Load(DefaultPaths())
  ├─ name == ""  → tui.Pick()            (Esc → return, nothing written)
  ├─ profile.Find(name)                  (unknown → error, nothing written)
  ├─ resolve region (flag > profile), validate format
  ├─ ensureSSOLogin: profile.SSORoot → aws.SSOTokenValid → aws.SSOLogin
  ├─ shell.Script: export AWS_PROFILE, AWS_REGION/AWS_DEFAULT_REGION (or unset), unset static creds
  ├─ Script.Write → $AWSP_EVAL_FILE (or stdout)
  └─ unless --no-verify: aws.CallerIdentity → stderr (a failure is a warning, not an error)
```

## Security notes

- Every value goes through `shell.QuotePOSIX` / `shell.QuoteFish`. Variable names are checked against `^[A-Za-z_][A-Za-z0-9_]*$`. Tests round-trip hostile values (`$(…)`, backticks, quotes, newlines) through real shells.
- Region values are checked against the AWS region format before they're written.
- Secrets are never read into output. The profile loader keeps only non-secret fields, and the SSO token is only checked for expiry.
- AWS files are opened read-only for normal switching; only `--default` / `awsp default` rewrites section headers atomically while preserving `0600` permissions and existing formatting.
