# Troubleshooting

## "shell integration is not loaded, so your shell was not changed"

You ran `awsp-bin` directly, or the `awsp` function isn't defined. Check with `type awsp`. It should say "awsp is a function". If it doesn't, add the `init` line for your shell (see [usage.md](usage.md#shell-setup)) and open a new terminal.

## The profile didn't change

- Make sure you're running `awsp` (the function), not `awsp-bin`.
- `echo $AWS_PROFILE` shows what the current shell is using. Each terminal has its own profile, so switching in one terminal doesn't affect the others.
- If `AWS_ACCESS_KEY_ID` gets set again by something else (a `.envrc`, your rc file), those keys take precedence over `AWS_PROFILE`. awsp clears them when you switch, but something may be setting them again.

## `profile "x" not found`

Run `awsp list` to see what awsp found. Profiles in `~/.aws/config` need the `profile ` prefix (`[profile x]`); only `[default]` doesn't. Check `AWS_CONFIG_FILE` / `AWS_SHARED_CREDENTIALS_FILE` if you use non-default paths.

## SSO login loops or keeps prompting

- AWS CLI v2 has to be installed: `aws --version`.
- Run `awsp login <profile>` to force a fresh login.
- If several profiles share an `sso_session`, one login covers all of them. If they use legacy `sso_start_url` settings, make sure the URLs match exactly, including any trailing `/`.
- Use `--no-login` to switch without trying to log in.

## "could not verify identity"

This is a warning: the profile was still switched. Common causes are an expired SSO session (`awsp login`), a role you're not allowed to assume, or no network. Use `--no-verify` to skip the check.

## The TUI looks wrong or doesn't appear

- The TUI needs a real terminal. Inside scripts, pass a profile name instead: `awsp prod`.
- Some terminals that don't answer colour queries can make the TUI take a few seconds to start. Setting `TERM=xterm-256color` usually helps.

## Tab completion doesn't work

- bash needs the `bash-completion` package.
- zsh needs `compinit` to run **before** the `awsp-bin init zsh` line in `~/.zshrc`.
- Run `awsp-bin init <shell>` to see exactly what gets loaded.
