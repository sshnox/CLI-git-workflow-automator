# gitflow

> A friendly git workflow automator — branch cleanup, interactive rebases, and PR-ready conventional commits from your terminal.

[![Go Reference](https://pkg.go.dev/badge/github.com/sshnox/gitflow.svg)](https://pkg.go.dev/github.com/sshnox/gitflow)
[![Go Report Card](https://goreportcard.com/badge/github.com/sshnox/gitflow)](https://goreportcard.com/report/github.com/sshnox/gitflow)
[![CI](https://github.com/sshnox/gitflow/actions/workflows/ci.yml/badge.svg)](https://github.com/sshnox/gitflow/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

`gitflow` wraps the `git` you already know and makes the tedious parts pleasant:

- **Interactive conventional commits** with a short prompt flow (type, scope, subject, body, footer).
- **Branch cleanup** that finds and removes branches already merged into `main` *and* branches whose remote has been deleted (the squash-merge case most tools miss).
- **Safe rebases** — always fetch first, always rebase onto the latest upstream tip, warn before touching a dirty tree.
- **Honest sync** — fast-forwards when it's safe, refuses to silently create merge commits.
- **Respects your git** — honors your `.gitconfig`, aliases, hooks (pre-commit, commit-msg), signing keys, and credential helper. `gitflow` never replaces `git`; it only wraps it.

## Install

### Homebrew (macOS / Linux)

> Coming soon — requires the [homebrew-tap](https://github.com/sshnox/homebrew-tap) repo to be set up.

```bash
brew install sshnox/tap/gitflow
```

### Go

```bash
go install github.com/sshnox/gitflow/cmd/gitflow@latest
```

### From source

```bash
git clone https://github.com/sshnox/gitflow
cd gitflow
go mod tidy     # fetch dependencies on first clone
make install
```

### Binaries

Grab a prebuilt binary from the [releases page](https://github.com/sshnox/gitflow/releases).

## Quick start

```bash
# Check your setup.
gitflow doctor

# Make a conventional commit, interactively.
git add -p
gitflow commit

# Clean up branches that are already merged.
gitflow cleanup

# Rebase your feature branch onto latest main.
gitflow rebase

# See where you are.
gitflow status
```

## Commands

### `gitflow commit`

Walks you through a conventional commit:

```
? Type of change: feat: a new feature
? Scope (optional): auth
? Short subject: add magic-link login
? Is this a breaking change? No
? Add a longer body? No
? Issue reference (optional): Closes #42

Commit preview
─────────────────────
feat(auth): add magic-link login

Closes #42

? Commit with this message? Yes
✓ committed
```

Non-interactive for CI or aliases:

```bash
gitflow commit -t fix -s api -m "handle nil token" -y
```

### `gitflow cleanup`

Deletes local branches that are safe to remove:

- Branches fully merged into the default branch.
- Branches whose upstream has been deleted (the "gone" state after a squash-merge PR on GitHub).

Protected branches (`main`, `master`, `develop`, `dev`, plus anything in `gitflow.protected`) and the current branch are never deleted.

```bash
gitflow cleanup              # interactive multi-select
gitflow cleanup --dry-run    # preview
gitflow cleanup -y           # non-interactive
gitflow cleanup --gone       # only "gone" branches (safest)
```

To add more protected branches:

```bash
git config --global gitflow.protected "staging,release/*"
```

### `gitflow rebase`

Rebases the current branch onto the latest `origin/<default>`. Fetches first, warns on dirty trees, and supports interactive rebases:

```bash
gitflow rebase           # rebase onto origin/main
gitflow rebase -i        # interactive — squash, reword, reorder
gitflow rebase --onto develop
```

### `gitflow sync`

Fast-forward your branch if you're behind. Refuses to do anything destructive:

```
→ fetching remotes…
→ behind upstream by 3 commit(s) — fast-forwarding…
✓ fast-forwarded
```

If your branch has diverged, `sync` tells you to run `gitflow rebase` explicitly rather than guessing.

### `gitflow status`

A compact status view designed for humans:

```
gitflow status
─────────────────────
  branch:  feature/oauth
  sync:    2 ahead of upstream
  changes: staged (run `gitflow commit`)

  staged files:
    · cmd/server/auth.go
    · cmd/server/auth_test.go
```

### `gitflow doctor`

Sanity-checks your environment — git version, `user.name`, `user.email`, default branch detection, custom hooks paths.

## Design principles

1. **Wrap git, don't replace it.** Every operation shells out to `git`, so your `.gitconfig`, aliases, signing keys, and hooks all just work.
2. **Never destructive without a prompt.** No silent force-pushes, no auto-deletion of the current branch, no surprises.
3. **Fast and single-binary.** No runtime dependencies. `gitflow` is a single Go binary under 10 MB.
4. **Learnable in five minutes.** Each subcommand has a single clear purpose.

## Configuration

`gitflow` reads from your existing git config. Supported keys:

| Key | Purpose | Example |
|---|---|---|
| `gitflow.protected` | Extra branches to never delete (comma-separated) | `staging,release` |

## Development

```bash
make test      # run unit tests
make lint      # run go vet and golangci-lint if installed
make build     # build ./bin/gitflow
make install   # install to $GOBIN
```

## Contributing

Contributions are very welcome. Good first issues are labeled [`good first issue`](https://github.com/sshnox/gitflow/labels/good%20first%20issue).

Before opening a PR:

1. Run `make test` and `make lint`.
2. Use `gitflow commit` to write your commit (eat your own dog food).
3. Rebase onto the latest `main` with `gitflow rebase`.

## License

MIT — see [LICENSE](LICENSE).

## Acknowledgments

Inspired by [`gh`](https://cli.github.com/), [`lazygit`](https://github.com/jesseduffield/lazygit), and the countless custom git aliases maintained by developers everywhere. `gitflow` tries to be the sensible common denominator.
