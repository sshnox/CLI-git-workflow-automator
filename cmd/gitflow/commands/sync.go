package commands

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/sshnox/gitflow/internal/git"
	"github.com/sshnox/gitflow/internal/ui"
)

func newSyncCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "sync",
		Short: "Fetch and fast-forward the current branch",
		Long: `Safely syncs your current branch with its upstream.

  • Fetches all remotes with --prune
  • Shows how far ahead/behind you are
  • Fast-forwards if possible
  • Refuses to do anything destructive

For divergent branches, use ` + "`gitflow rebase`" + ` explicitly.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			g := git.New()
			if !g.IsRepo() {
				return fmt.Errorf("not inside a git repository")
			}

			current, err := g.CurrentBranch()
			if err != nil {
				return err
			}
			if current == "" {
				return fmt.Errorf("detached HEAD state — check out a branch first")
			}

			ui.Info("fetching remotes…")
			if err := g.Fetch(); err != nil {
				return err
			}

			if !g.BranchHasUpstream(current) {
				ui.Warn("%s has no upstream — nothing to sync", current)
				return nil
			}

			ahead, behind, err := g.AheadBehind(current)
			if err != nil {
				return err
			}

			switch {
			case ahead == 0 && behind == 0:
				ui.Success("up to date")
				return nil
			case ahead > 0 && behind == 0:
				ui.Info("ahead of upstream by %d commit(s) — nothing to pull", ahead)
				ui.Dim("  push with `git push` when ready")
				return nil
			case behind > 0 && ahead == 0:
				ui.Info("behind upstream by %d commit(s) — fast-forwarding…", behind)
				if err := g.RunInteractive("merge", "--ff-only", "@{upstream}"); err != nil {
					return err
				}
				ui.Success("fast-forwarded")
				return nil
			default:
				ui.Warn("diverged: %d ahead, %d behind", ahead, behind)
				ui.Dim("  run `gitflow rebase` to reapply your commits on top of upstream")
				return nil
			}
		},
	}

	return cmd
}
