# AGENTS.md

Instructions for AI coding agents (Claude Code, Codex, Cursor, …) working in this repository.

## Project overview

`awsp` is an AWS profile switcher written in Go. It reads `~/.aws/config` and
`~/.aws/credentials`, shows an interactive fuzzy-search TUI (Bubble Tea), and
switches profiles by setting `AWS_PROFILE` / `AWS_REGION` in the **current shell**.

Because a child process cannot modify its parent's environment, the binary
(`awsp-bin`) writes shell code to a temp file named by `$AWSP_EVAL_FILE`, and the
`awsp` shell function (installed via `eval "$(awsp-bin init bash)"`) sources that
file after a successful exit. Without `$AWSP_EVAL_FILE` the code goes to stdout.

See `docs/architecture.md` for details.

## Commands

| Task          | Command        |
|---------------|----------------|
| Build         | `make build`   |
| Test          | `make test`    |
| Lint          | `make lint`    |
| Install       | `make install` (to `~/.local/bin/awsp-bin`) |
| Release dry run | `make snapshot` |

## Layout

- `main.go` — entry point, holds ldflags version variables.
- `cmd/` — thin cobra commands only: parse flags, call `internal/*`, write output.
- `internal/profile` — load and merge AWS config/credentials profiles.
- `internal/shell` — the **only** place that produces shell code for eval.
- `internal/aws` — STS identity and SSO token cache / login.
- `internal/tui` — Bubble Tea picker.
- `docs/` — user and developer documentation.

## Hard rules

1. **Environment changes go only through `shell.Script.Write`**, never `fmt.Print`.
   In commands that change the environment (switch, `use`, `region`, `unset`), all
   human-readable output goes to **stderr**, because stdout is the eval fallback. Read-only
   commands (`list`, `current`, `prompt`, `version`, `init`) print to stdout.
2. **Never write** to `~/.aws/config` or `~/.aws/credentials` except via `profile.SetDefault` when `--default` / `awsp default` is explicitly requested (preserving formatting and `0600` credentials permissions).
3. **Never print secrets** (access keys, secret keys, session tokens, SSO tokens).
4. Every value emitted for eval must be quoted via `internal/shell` — never hand-format.
5. Any shell-output change must support **bash, zsh and fish** and be covered by tests.
6. Network calls (STS) must use a `context` with a timeout; `--no-verify` must skip the network entirely.

## Code style

- `gofmt` / `goimports`; `golangci-lint` must pass (`.golangci.yml`).
- Wrap errors with context: `fmt.Errorf("load config: %w", err)`.
- No package-level mutable state except cobra flag bindings.
- Table-driven tests; fixtures live in `testdata/` next to the test.
- Keep dependencies minimal; justify any new module in the PR description.

## Workflow

- Run `make test lint` before declaring work done.
- Update `docs/` and `CHANGELOG.md` (`[Unreleased]` section) when behavior, commands or flags change.
- Commit messages follow [Conventional Commits](https://www.conventionalcommits.org/)
  (`feat:`, `fix:`, `docs:`, `chore:`, `ci:`, `refactor:`, `test:`) — the release changelog is generated from them.

## Don'ts

- Don't run real `aws sso login` or call real AWS in tests.
- Don't read real `~/.aws` files in tests — point `AWS_CONFIG_FILE` / `AWS_SHARED_CREDENTIALS_FILE` at fixtures.
- Don't add Windows-specific code paths; supported targets are Linux and macOS.
