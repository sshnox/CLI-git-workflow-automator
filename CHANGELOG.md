# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added
- `gitflow commit` — interactive conventional commit builder with validation.
- `gitflow cleanup` — delete merged and "gone" local branches, with a protected list.
- `gitflow rebase` — safe rebase onto the latest default branch, with optional interactive mode.
- `gitflow sync` — fast-forward when safe, refuse when diverged.
- `gitflow status` — concise branch and sync summary.
- `gitflow doctor` — environment sanity checks.
- Cross-platform builds via GoReleaser (Linux, macOS, Windows on amd64/arm64).
- Homebrew tap integration.

[Unreleased]: https://github.com/sshnox/gitflow/compare/v0.1.0...HEAD
