# Changelog

All notable changes to this project are documented here.
The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/).

## [Unreleased]

### Added

- Interactive fuzzy-search TUI for picking an AWS profile.
- Shell integration for bash, zsh and fish (`awsp init <shell>`).
- Commands: `list`, `current`, `region`, `login`, `prompt`, `unset`, `version`.
- Automatic AWS SSO login when the cached token is missing or expired.
- STS caller identity check after switching (`--no-verify` to skip).
- GitHub Actions CI and GoReleaser-based release workflow.
