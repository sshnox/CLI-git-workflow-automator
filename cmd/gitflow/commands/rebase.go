package commands

import (
	"fmt"

	"github.com/AlecAivazis/survey/v2"
	"github.com/spf13/cobra"
	"github.com/sshnox/gitflow/internal/git"
	"github.com/sshnox/gitflow/internal/ui"
)

func newRebaseCmd() *cobra.Command {
	var (
		onto        string
		interactive bool
	)

	cmd := &cobra.Command{
		Use:   "rebase",
		Short: "Rebase the current branch onto the default branch",
		Long: `Rebases your current branch onto the latest default branch (usually main).

gitflow fetches first so you always rebase onto the latest tip, warns you
about uncommitted changes, and can launch an interactive rebase to clean
up your commits before opening a PR.

Examples:
  gitflow rebase           # rebase onto origin/main
  gitflow rebase -i        # interactive rebase
  gitflow rebase --onto develop`,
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

			// Dirty tree check — rebase on a dirty tree is a recipe for pain.
			unstaged, _ := g.HasUnstagedChanges()
			staged, _ := g.HasStagedChanges()
			if unstaged || staged {
				ui.Warn("working tree has uncommitted changes")
				ui.Dim("  git will abort the rebase if there are conflicts.")
				proceed := false
				if err := survey.AskOne(&survey.Confirm{
					Message: "Continue anyway?",
					Default: false,
				}, &proceed); err != nil {
					return err
				}
				if !proceed {
					return nil
				}
			}

			base := onto
			if base == "" {
				base, err = g.DefaultBranch()
				if err != nil {
					return err
				}
			}
			if base == current {
				return fmt.Errorf("cannot rebase %s onto itself", current)
			}

			ui.Info("fetching latest %s…", base)
			if err := g.Fetch(); err != nil {
				ui.Warn("fetch failed: %v", err)
			}

			ui.Info("rebasing %s onto origin/%s…", current, base)

			// We target origin/<base> rather than the local base, so users don't
			// need to switch branches and pull before rebasing.
			target := "origin/" + base
			if err := g.Rebase(target, interactive); err != nil {
				ui.Error("rebase failed — resolve conflicts and run `git rebase --continue`")
				return err
			}

			ui.Success("rebased %s onto %s", current, target)
			return nil
		},
	}

	cmd.Flags().StringVar(&onto, "onto", "", "target branch to rebase onto (default: repo default)")
	cmd.Flags().BoolVarP(&interactive, "interactive", "i", false, "run interactive rebase")

	return cmd
}
