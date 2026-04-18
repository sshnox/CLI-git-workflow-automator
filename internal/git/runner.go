// Package git is a thin wrapper around the git CLI. We shell out rather than
// use a go-git library on purpose: it guarantees we honor the user's full
// .gitconfig (aliases, signing keys, hooks, credential helpers, etc.) exactly
// as plain git would.
package git

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// Runner executes git commands against a specific working directory.
// Keep this tiny and boring — it's the foundation everything else stands on.
type Runner struct {
	workDir string
}

// New returns a Runner for the current working directory.
func New() *Runner {
	wd, _ := os.Getwd()
	return &Runner{workDir: wd}
}

// NewIn returns a Runner for a specific directory (mostly useful for tests).
func NewIn(dir string) *Runner {
	return &Runner{workDir: dir}
}

// run executes git with the given args and captures stdout/stderr separately.
// stderr is preserved on error so the caller can surface git's real message.
func (r *Runner) run(args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = r.workDir

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return "", fmt.Errorf("git %s: %s", strings.Join(args, " "), msg)
	}

	return strings.TrimSpace(stdout.String()), nil
}

// RunInteractive runs git with stdio attached to the user's terminal.
// Used for commands like `git commit` (spawns editor) and interactive rebases.
func (r *Runner) RunInteractive(args ...string) error {
	cmd := exec.Command("git", args...)
	cmd.Dir = r.workDir
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// IsRepo reports whether the working directory is inside a git repository.
func (r *Runner) IsRepo() bool {
	_, err := r.run("rev-parse", "--is-inside-work-tree")
	return err == nil
}

// CurrentBranch returns the name of the checked-out branch, or "" for a
// detached HEAD.
func (r *Runner) CurrentBranch() (string, error) {
	out, err := r.run("rev-parse", "--abbrev-ref", "HEAD")
	if err != nil {
		return "", err
	}
	if out == "HEAD" {
		return "", nil
	}
	return out, nil
}

// DefaultBranch returns the repo's default branch, preferring the value
// configured for the origin remote and falling back to main/master.
func (r *Runner) DefaultBranch() (string, error) {
	// Ask origin what its HEAD points to.
	if out, err := r.run("symbolic-ref", "refs/remotes/origin/HEAD"); err == nil {
		// Output looks like "refs/remotes/origin/main".
		parts := strings.Split(out, "/")
		if len(parts) > 0 {
			return parts[len(parts)-1], nil
		}
	}
	// Fallback: check which of main/master actually exists.
	for _, candidate := range []string{"main", "master"} {
		if _, err := r.run("rev-parse", "--verify", candidate); err == nil {
			return candidate, nil
		}
	}
	return "", fmt.Errorf("could not determine default branch")
}

// LocalBranches returns all local branch names (excluding HEAD).
func (r *Runner) LocalBranches() ([]string, error) {
	out, err := r.run("for-each-ref", "--format=%(refname:short)", "refs/heads/")
	if err != nil {
		return nil, err
	}
	if out == "" {
		return nil, nil
	}
	return strings.Split(out, "\n"), nil
}

// MergedBranches returns local branches that have been merged into base.
func (r *Runner) MergedBranches(base string) ([]string, error) {
	out, err := r.run("branch", "--merged", base, "--format=%(refname:short)")
	if err != nil {
		return nil, err
	}
	var merged []string
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		// Skip the base branch itself and any empty lines.
		if line == "" || line == base {
			continue
		}
		merged = append(merged, line)
	}
	return merged, nil
}

// BranchHasUpstream reports whether the branch is tracking a remote.
func (r *Runner) BranchHasUpstream(branch string) bool {
	_, err := r.run("rev-parse", "--abbrev-ref", branch+"@{upstream}")
	return err == nil
}

// IsBranchGone reports whether the branch's upstream has been deleted
// (the classic "branch is gone" state after a squash-merge).
func (r *Runner) IsBranchGone(branch string) bool {
	out, err := r.run("for-each-ref", "--format=%(upstream:track)", "refs/heads/"+branch)
	if err != nil {
		return false
	}
	return strings.Contains(out, "gone")
}

// BranchLastCommitDate returns the author date of the branch's tip as a
// Unix timestamp string — fine for sorting, no need to parse.
func (r *Runner) BranchLastCommitDate(branch string) (string, error) {
	return r.run("log", "-1", "--format=%at", branch)
}

// DeleteBranch removes a local branch. If force is true, -D is used, which
// allows deleting unmerged branches.
func (r *Runner) DeleteBranch(branch string, force bool) error {
	flag := "-d"
	if force {
		flag = "-D"
	}
	_, err := r.run("branch", flag, branch)
	return err
}

// diffQuiet runs `git diff [--cached] --quiet` in the Runner's workDir and
// interprets the exit code: 0 = clean, 1 = differences, anything else = error.
func (r *Runner) diffQuiet(cached bool) (bool, error) {
	args := []string{"diff", "--quiet"}
	if cached {
		args = []string{"diff", "--cached", "--quiet"}
	}
	cmd := exec.Command("git", args...)
	cmd.Dir = r.workDir
	err := cmd.Run()
	if err == nil {
		return false, nil
	}
	if exitErr, ok := err.(*exec.ExitError); ok && exitErr.ExitCode() == 1 {
		return true, nil
	}
	return false, err
}

// HasStagedChanges reports whether there are changes in the index.
func (r *Runner) HasStagedChanges() (bool, error) {
	return r.diffQuiet(true)
}

// HasUnstagedChanges reports whether there are unstaged changes in the working tree.
func (r *Runner) HasUnstagedChanges() (bool, error) {
	return r.diffQuiet(false)
}

// StagedFiles returns the list of files currently staged for commit.
func (r *Runner) StagedFiles() ([]string, error) {
	out, err := r.run("diff", "--cached", "--name-only")
	if err != nil {
		return nil, err
	}
	if out == "" {
		return nil, nil
	}
	return strings.Split(out, "\n"), nil
}

// Commit creates a commit with the given message. Respects all hooks
// (pre-commit, commit-msg, etc.) — we do not pass --no-verify.
func (r *Runner) Commit(message string) error {
	return r.RunInteractive("commit", "-m", message)
}

// Fetch runs `git fetch --all --prune` to refresh remotes and clean stale refs.
func (r *Runner) Fetch() error {
	return r.RunInteractive("fetch", "--all", "--prune")
}

// AheadBehind returns how many commits the branch is ahead and behind its
// upstream. Returns (0, 0) if the branch has no upstream.
func (r *Runner) AheadBehind(branch string) (ahead, behind int, err error) {
	if !r.BranchHasUpstream(branch) {
		return 0, 0, nil
	}
	out, err := r.run("rev-list", "--left-right", "--count", branch+"...@{upstream}")
	if err != nil {
		return 0, 0, err
	}
	parts := strings.Fields(out)
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("unexpected rev-list output: %q", out)
	}
	fmt.Sscanf(parts[0], "%d", &ahead)
	fmt.Sscanf(parts[1], "%d", &behind)
	return ahead, behind, nil
}

// ConfigGet reads a git config value. Returns "" if the key is not set.
func (r *Runner) ConfigGet(key string) string {
	out, _ := r.run("config", "--get", key)
	return out
}

// Rebase runs an interactive rebase against the given base.
func (r *Runner) Rebase(base string, interactive bool) error {
	args := []string{"rebase"}
	if interactive {
		args = append(args, "-i")
	}
	args = append(args, base)
	return r.RunInteractive(args...)
}
