# Changelog

All notable changes to this project are documented here.
The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/).

## [Unreleased]

## [0.1.1] - 2026-12-02

### Added

- `awsp default [profile]` command and `-d` / `--default` switch flag to promote a profile to `[default]` in AWS config/credentials while restoring the previous `[default]` back to its original name (or backing up an untracked `[default]` as `default-original`).

### Fixed

- Region picker now matches region names (e.g. "singapore"), not only region codes.
- Picker help line no longer advertises `j`/`k`, which start a search.

## [0.1.0] - 2026-11-30

### Added

- Interactive fuzzy-search TUI for picking an AWS profile.
- Shell integration for bash, zsh and fish (`awsp init <shell>`).
- Commands: `list`, `current`, `region`, `login`, `prompt`, `unset`, `version`.
- Automatic AWS SSO login when the cached token is missing or expired.
- STS caller identity check after switching (`--no-verify` to skip).
- GitHub Actions CI and GoReleaser-based release workflow.

[Unreleased]: https://github.com/theopslabs/aws-profile-switcher/compare/v0.1.1...HEAD
[0.1.1]: https://github.com/theopslabs/aws-profile-switcher/compare/v0.1.0...v0.1.1
[0.1.0]: https://github.com/theopslabs/aws-profile-switcher/releases/tag/v0.1.0
