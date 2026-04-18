# Contributing to gitflow

First off: thank you. Open-source tools live and die by their contributors, and I'm glad you're here.

This guide is short on purpose — the goal is to make it easy to help.

## Ways to contribute

- **Report bugs.** Open an issue with the output of `gitflow doctor` and steps to reproduce.
- **Suggest features.** Open an issue first so we can discuss scope before you write code.
- **Fix issues labeled [`good first issue`](https://github.com/sshnox/gitflow/labels/good%20first%20issue).** These are scoped specifically for new contributors.
- **Improve docs.** Typos, missing examples, unclear wording — all welcome.

## Development setup

You need Go 1.22 or newer.

```bash
git clone https://github.com/sshnox/gitflow
cd gitflow
make test
make build       # builds ./bin/gitflow
./bin/gitflow doctor
```

## Project layout

```
cmd/gitflow/           # entry point + cobra commands
  commands/            # one file per subcommand
internal/
  git/                 # thin wrapper around the git CLI
  commit/              # conventional commit builder + validator
  ui/                  # output helpers (colors, prefixes)
```

Two rules about the layout:

1. **`internal/git` always shells out to the real `git` binary.** Do not pull in `go-git` or similar libraries. The whole point of this project is that users' existing `.gitconfig`, hooks, signing keys, and credential helpers just work — and that only holds if we call `git` the way they would.
2. **`internal/ui` is the only package that writes to stderr/stdout.** Commands should call helpers like `ui.Success`, `ui.Error`, `ui.Info` rather than using `fmt.Println` directly. This keeps output consistent and makes it easy to add `--quiet` or `--no-color` flags later.

## Making a change

1. Fork and clone.
2. Create a branch: `git switch -c feat/your-thing`.
3. Make your changes.
4. Add tests where they make sense. The `internal/commit` package is a good example of a pure unit-testable module.
5. Run the checks:
   ```bash
   make fmt
   make lint
   make test
   ```
6. Commit. Use `gitflow commit` — we eat our own dog food, and CI will reject non-conventional commit messages on the `main` branch.
7. Push and open a PR against `main`.

## Style

- Format with `gofmt -s`.
- Exported identifiers get doc comments; single-sentence is fine.
- Comments explain **why**, not what. If a block of code is tricky, leave a breadcrumb for the next reader.
- Error messages are lowercase and don't end with punctuation (Go convention).
- User-facing output (via `ui.*`) is sentence case and human-friendly.

## Adding a new subcommand

1. Create `cmd/gitflow/commands/<name>.go`.
2. Export a `new<Name>Cmd() *cobra.Command` function.
3. Register it in `cmd/gitflow/commands/root.go`.
4. Update the README with an example.
5. Add tests in the same package if the command has non-trivial logic worth isolating.

Good subcommands have one clear purpose. If your command description needs the word "and" more than once, it's probably two commands.

## Releases

Releases are automated via [GoReleaser](https://goreleaser.com). A maintainer pushes a tag (`v1.2.3`), and CI builds binaries for Linux/macOS/Windows on x86_64 and arm64, publishes them to GitHub Releases, and updates the Homebrew tap.

## Code of conduct

Be kind. Assume good intent. No harassment, no personal attacks, no hate speech. Maintainers will remove contributions and contributors who violate this.

## Questions?

Open a [discussion](https://github.com/sshnox/gitflow/discussions) — no question is too small.
