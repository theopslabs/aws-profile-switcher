# awsp — AWS profile switcher

[![CI](https://github.com/theopslabs/aws-profile-switcher/actions/workflows/ci.yml/badge.svg)](https://github.com/theopslabs/aws-profile-switcher/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/theopslabs/aws-profile-switcher)](https://github.com/theopslabs/aws-profile-switcher/releases/latest)
[![Go Reference](https://pkg.go.dev/badge/github.com/theopslabs/aws-profile-switcher.svg)](https://pkg.go.dev/github.com/theopslabs/aws-profile-switcher)

Switch AWS profiles in your **current shell** with a fast, fuzzy-search terminal UI.

![awsp demo: typing "stag" in the picker switches to the staging profile and shows the verified account](docs/assets/awsp-demo.gif)

- Fuzzy search over every profile in `~/.aws/config` and `~/.aws/credentials`
- Sets `AWS_PROFILE` / `AWS_REGION` per terminal without touching your AWS files (or swap `[default]` explicitly with `--default` / `awsp default`)
- Runs `aws sso login` automatically when the SSO session has expired, including for role profiles that chain off SSO
- Checks who you are after switching (STS `GetCallerIdentity`)
- Region picker, prompt segment, and tab completion for bash, zsh and fish

## Quick start

```bash
# 1. Install (or download a release, see docs/usage.md)
go install github.com/theopslabs/aws-profile-switcher@latest
mv "$(go env GOPATH)/bin/aws-profile-switcher" ~/.local/bin/awsp-bin

# 2. Add the shell integration to your rc file
echo 'eval "$(awsp-bin init bash)"' >> ~/.bashrc     # zsh: ~/.zshrc  ·  fish: awsp-bin init fish | source
exec $SHELL

# 3. Switch
awsp
```

| Command                | What it does                                     |
|------------------------|--------------------------------------------------|
| `awsp`                 | Interactive picker                               |
| `awsp <profile>`       | Switch directly (`-r <region>` to override, `-d` to set as default) |
| `awsp default [profile]` | Promote a profile to `[default]` (restores previous default's name) |
| `awsp list`            | List profiles (`*` marks the active one)         |
| `awsp current`         | Active profile, region, account and ARN          |
| `awsp region [name]`   | Set the region (picker if no name given)         |
| `awsp login [profile]` | Force an SSO login                               |
| `awsp prompt`          | `profile@region` for your shell prompt           |
| `awsp unset`           | Clear `AWS_PROFILE` / `AWS_REGION`               |

## Documentation

- [Usage](docs/usage.md): install, shell setup, every command and flag, prompt integration
- [Configuration](docs/configuration.md): supported profile types, environment variables, SSO cache
- [Architecture](docs/architecture.md): how a binary changes your shell's environment
- [Development](docs/development.md): build, test, lint and the release process
- [Troubleshooting](docs/troubleshooting.md)

## License

[MIT](LICENSE)
