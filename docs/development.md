# Development

## Prerequisites

- Go 1.24+ (the minimum version in `go.mod`; CI also tests the latest stable)
- [golangci-lint](https://golangci-lint.run/) v2
- [GoReleaser](https://goreleaser.com/) v2 (only needed for local release dry runs)
- Optional: `zsh` and `fish`, so the shell round-trip tests run for those shells too (they're skipped if missing)

## Common tasks

```bash
make build      # ./awsp-bin with version info from git
make test       # go test -race ./...
make cover      # coverage summary
make lint       # golangci-lint run
make install    # install to ~/.local/bin (PREFIX=... to change)
make snapshot   # goreleaser release --snapshot --clean → dist/
```

Try a local build without touching your shell config:

```bash
make build
eval "$(./awsp-bin init bash --bin "$PWD/awsp-bin")"
awsp list
```

## Testing conventions

- Use table-driven tests, with fixtures in `testdata/` next to the test.
- Never read the real `~/.aws`. Point `AWS_CONFIG_FILE` / `AWS_SHARED_CREDENTIALS_FILE` at fixtures and set `HOME` to `t.TempDir()`. `cmd/cmd_test.go` has a `setup` helper for this.
- Never call AWS or run `aws sso login` in tests. Use `--no-verify` / `--no-login`, and test the SSO cache logic with fake token files.
- The TUI model is tested by sending `tea.KeyMsg`s to `Update`. See `internal/tui/picker_test.go`.

## Code conventions

See [`AGENTS.md`](../AGENTS.md) for the full rules. In short:

- Only `internal/shell` produces shell code.
- Human-readable output from switching commands goes to stderr.
- Never write to the AWS files or print secrets.

## Commit messages

Use [Conventional Commits](https://www.conventionalcommits.org/). The release changelog is generated from them:

| Prefix                                | Changelog section    |
|---------------------------------------|----------------------|
| `feat:`                               | Features             |
| `fix:`                                | Bug fixes            |
| `refactor:`, `perf:`, …               | Other changes        |
| `docs:`, `chore:`, `test:`, `ci:`     | Left out             |

## CI

`.github/workflows/ci.yml` runs on pushes to `main` and on pull requests:

- **test**: on Ubuntu with Go 1.24 and stable, and on macOS with stable. It installs zsh/fish, checks `go mod tidy`, then runs `go vet` and `go test -race`.
- **lint**: `golangci-lint`.
- **release-check**: `goreleaser check` and a snapshot build, so release config problems show up before you tag.

Dependabot (`.github/dependabot.yml`) opens weekly PRs for Go modules (grouped AWS SDK and Charm updates) and for GitHub Actions.

## Release process

Releases are fully automated by `.github/workflows/release.yml` and `.goreleaser.yaml`.

1. Make sure `main` is green.
2. In `CHANGELOG.md`, move the `[Unreleased]` entries under a new `## [x.y.z] - YYYY-MM-DD` heading and commit (`chore: release vX.Y.Z`).
3. Tag and push:
   ```bash
   git tag -a v0.1.0 -m "v0.1.0"
   git push origin v0.1.0
   ```
4. The workflow runs the tests, then GoReleaser:
   - builds `awsp-bin` for linux and darwin on amd64 and arm64 (`CGO_ENABLED=0`, version from ldflags)
   - packs `awsp_<version>_<os>_<arch>.tar.gz` with README, LICENSE, CHANGELOG and docs
   - writes `checksums.txt` (SHA-256)
   - creates the GitHub Release with a grouped changelog. Tags like `v1.0.0-rc.1` are marked as pre-releases.

Dry run before tagging:

```bash
goreleaser check
goreleaser release --snapshot --clean
./dist/awsp_linux_amd64_v1/awsp-bin version
```

### Possible additions

- Homebrew tap: add a `brews:` section with a `HOMEBREW_TAP_TOKEN` secret.
- `.deb` / `.rpm` packages: add an `nfpms:` section.
- Signing: add `signs:` with cosign keyless signing (`id-token: write` permission).
