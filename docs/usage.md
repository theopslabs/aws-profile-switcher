# Usage

## Install

The binary is called `awsp-bin`. You run it through the `awsp` shell function (see [Shell setup](#shell-setup)).

### From a GitHub release (recommended)

Pick your platform: `linux` or `darwin`, and `amd64` or `arm64`.

```bash
VERSION=0.1.0           # see https://github.com/theopslabs/aws-profile-switcher/releases
OS=linux ARCH=amd64
BASE=https://github.com/theopslabs/aws-profile-switcher/releases/download/v$VERSION
curl -fsSLO "$BASE/awsp_${VERSION}_${OS}_${ARCH}.tar.gz"
curl -fsSLO "$BASE/checksums.txt"
grep " awsp_${VERSION}_${OS}_${ARCH}.tar.gz\$" checksums.txt | sha256sum -c -   # macOS: shasum -a 256 -c -
tar -xzf "awsp_${VERSION}_${OS}_${ARCH}.tar.gz" awsp-bin
install -m 0755 awsp-bin ~/.local/bin/awsp-bin
```

### With Go

```bash
go install github.com/theopslabs/aws-profile-switcher@latest
mv "$(go env GOPATH)/bin/aws-profile-switcher" ~/.local/bin/awsp-bin
```

### From source

```bash
git clone https://github.com/theopslabs/aws-profile-switcher && cd aws-profile-switcher
make install            # builds and installs to ~/.local/bin/awsp-bin
```

## Shell setup

Add one line to your shell's startup file, then open a new terminal:

| Shell | File                          | Line                               |
|-------|-------------------------------|------------------------------------|
| bash  | `~/.bashrc`                   | `eval "$(awsp-bin init bash)"`     |
| zsh   | `~/.zshrc` (after `compinit`) | `eval "$(awsp-bin init zsh)"`      |
| fish  | `~/.config/fish/config.fish`  | `awsp-bin init fish \| source`     |

This defines an `awsp` function and turns on tab completion for profile and region names.
Options for `init`:

| Flag              | Default    | Description                       |
|-------------------|------------|-----------------------------------|
| `--name`          | `awsp`     | Name of the shell function        |
| `--bin`           | `awsp-bin` | Binary the function calls         |
| `--no-completion` | `false`    | Don't set up tab completion       |

## Commands

### `awsp [profile]`: switch profile

With no argument, `awsp` opens the picker. Start typing to fuzzy-filter. Use ↑/↓ to move, Enter to select, and Esc to clear the filter or quit. The cursor starts on the active profile, which is marked `●`.

Switching:

1. Runs `aws sso login` first if the profile (or the profile it chains from via `source_profile`) uses SSO and has no valid cached token.
2. Sets `AWS_PROFILE`, and sets `AWS_REGION` and `AWS_DEFAULT_REGION` to the profile's region. If the profile has no region, both are unset.
3. Unsets `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY` and `AWS_SESSION_TOKEN` if they are set, because they would override `AWS_PROFILE`.
4. Prints the account and ARN from STS.

| Flag             | Description                                                  |
|------------------|--------------------------------------------------------------|
| `-r, --region`   | Use this region instead of the profile's region              |
| `-d, --default`  | Promote this profile to `[default]` in AWS config/credentials |
| `--no-verify`    | Skip the STS identity check (no network calls)               |
| `--no-login`     | Never run `aws sso login` automatically                      |

`awsp use <profile>` does the same thing. Use it if a profile has the same name as a subcommand (e.g. a profile called `list`).

### `awsp default [profile]`

Promotes the selected profile (or opens the picker if omitted) to `[default]` in `~/.aws/config` and `~/.aws/credentials`, and sets `AWS_PROFILE=default` in the current shell.

When you later set a different profile as default, awsp restores the previous `[default]` back to its original name. Any pre-existing untracked `[default]` is preserved as `default-original`. Accepts `-r`/`--region`, `--no-verify` and `--no-login`.

### `awsp list` (alias `ls`)

Prints a table of profiles with their type, region and account/role. The active one is marked `*`. Use `--names` to print only names, one per line, which is handy in scripts.

### `awsp current` (alias `whoami`)

Shows the active profile, region, account and ARN. Use `--no-verify` to show only the environment values without calling STS.

### `awsp region [region]`

Sets `AWS_REGION` and `AWS_DEFAULT_REGION`. With no argument it opens a region picker.

### `awsp login [profile]`

Forces `aws sso login` for the profile, or for `$AWS_PROFILE` if you don't give one. For role profiles, it logs in to the SSO profile they chain from.

### `awsp prompt`

Prints `profile@region`, or nothing when no profile is set. It only reads environment variables, so it's safe to call on every prompt. Use `--no-region` to print just the profile.

```bash
# bash / zsh
# call awsp-bin directly so the wrapper doesn't run on every prompt
PS1='$(awsp-bin prompt | sed "s/.*/[&] /")'"$PS1"
```

```toml
# starship: ~/.config/starship.toml
[custom.awsp]
command = "awsp-bin prompt"
when = 'test -n "$AWS_PROFILE"'
format = "[☁ $output]($style) "
style = "bold yellow"
```

(Starship also has a built-in `aws` module that reads the same variables.)

### `awsp unset` (alias `clear`)

Unsets `AWS_PROFILE`, `AWS_REGION` and `AWS_DEFAULT_REGION`.

### `awsp version` / `awsp --version`

Prints the version, commit and build date.

### `awsp completion <shell>`

Prints the raw completion script. `awsp-bin init` already loads it.

## Using it without the shell function

`awsp-bin` prints shell code when `AWSP_EVAL_FILE` isn't set, so you can eval it yourself:

```bash
eval "$(awsp-bin prod-admin --no-verify)"
```
