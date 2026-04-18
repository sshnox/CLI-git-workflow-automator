package commands

import (
	"fmt"
	"strings"

	"github.com/AlecAivazis/survey/v2"
	"github.com/spf13/cobra"
	"github.com/sshnox/gitflow/internal/git"
	"github.com/sshnox/gitflow/internal/ui"
)

// protectedBranches are never offered for deletion. Users can extend this
// via gitconfig: `git config --global gitflow.protected "develop,staging"`.
var protectedBranches = map[string]bool{
	"main":    true,
	"master":  true,
	"develop": true,
	"dev":     true,
}

func newCleanupCmd() *cobra.Command {
	var (
		dryRun    bool
		autoYes   bool
		keepBase  bool
		onlyGone  bool
	)

	cmd := &cobra.Command{
		Use:   "cleanup",
		Short: "Delete merged and orphaned local branches",
		Long: `Finds local branches that are safe to delete:

  • Branches already merged into the default branch
  • Branches whose upstream remote has been deleted (e.g. after a squash-merge PR)

Protected branches (main, master, develop, dev, and anything in
gitflow.protected) are never touched. The current branch is never touched.

Examples:
  gitflow cleanup              # interactive prompt
  gitflow cleanup --dry-run    # show what would be deleted
  gitflow cleanup -y           # delete without prompting
  gitflow cleanup --gone       # only delete 'gone' branches (safest)`,
		RunE: func(cmd *cobra.Command, args []string) error {
			g := git.New()
			if !g.IsRepo() {
				return fmt.Errorf("not inside a git repository")
			}

			// Fetch first so we have fresh info on what's merged and what's gone.
			ui.Info("fetching remotes…")
			if err := g.Fetch(); err != nil {
				// Non-fatal: offline users still want cleanup to work on local info.
				ui.Warn("fetch failed: %v (continuing with local info)", err)
			}

			current, err := g.CurrentBranch()
			if err != nil {
				return err
			}
			base, err := g.DefaultBranch()
			if err != nil {
				return err
			}

			// Build the protected set, extended by config.
			protected := make(map[string]bool, len(protectedBranches))
			for k, v := range protectedBranches {
				protected[k] = v
			}
			if extra := g.ConfigGet("gitflow.protected"); extra != "" {
				for _, b := range strings.Split(extra, ",") {
					protected[strings.TrimSpace(b)] = true
				}
			}
			if keepBase {
				protected[base] = true
			}

			candidates, err := findCleanupCandidates(g, base, current, protected, onlyGone)
			if err != nil {
				return err
			}

			if len(candidates) == 0 {
				ui.Success("nothing to clean up")
				return nil
			}

			ui.Header(fmt.Sprintf("Found %d branch(es) to clean up", len(candidates)))
			for _, c := range candidates {
				fmt.Fprintf(cmd.OutOrStderr(), "  %s  %s\n", formatReason(c.reason), c.name)
			}
			fmt.Fprintln(cmd.OutOrStderr())

			if dryRun {
				ui.Info("dry run: no branches deleted")
				return nil
			}

			toDelete := make([]string, 0, len(candidates))
			if autoYes {
				for _, c := range candidates {
					toDelete = append(toDelete, c.name)
				}
			} else {
				options := make([]string, len(candidates))
				defaults := make([]string, 0, len(candidates))
				for i, c := range candidates {
					options[i] = c.name + "  " + formatReason(c.reason)
					// Default-check only "merged" candidates — "gone" ones may have
					// unmerged commits if the user squash-merged on GitHub.
					if c.reason == reasonMerged {
						defaults = append(defaults, options[i])
					}
				}
				var selected []string
				if err := survey.AskOne(&survey.MultiSelect{
					Message: "Select branches to delete:",
					Options: options,
					Default: defaults,
				}, &selected); err != nil {
					return err
				}
				for _, s := range selected {
					// Strip back to just the branch name.
					name := strings.Fields(s)[0]
					toDelete = append(toDelete, name)
				}
			}

			if len(toDelete) == 0 {
				ui.Info("nothing selected")
				return nil
			}

			deleted, failed := 0, 0
			for _, name := range toDelete {
				// For merged branches, -d is safe. For "gone" branches we need -D
				// because git doesn't know they've been integrated (squash-merge).
				reason := reasonFor(candidates, name)
				force := reason == reasonGone
				if err := g.DeleteBranch(name, force); err != nil {
					ui.Error("failed to delete %s: %v", name, err)
					failed++
					continue
				}
				ui.Success("deleted %s", name)
				deleted++
			}

			fmt.Fprintln(cmd.OutOrStderr())
			ui.Info("cleaned %d branch(es), %d failed", deleted, failed)
			return nil
		},
	}

	cmd.Flags().BoolVarP(&dryRun, "dry-run", "n", false, "show what would be deleted without deleting")
	cmd.Flags().BoolVarP(&autoYes, "yes", "y", false, "delete without confirmation")
	cmd.Flags().BoolVar(&keepBase, "keep-base", true, "always keep the default branch")
	cmd.Flags().BoolVar(&onlyGone, "gone", false, "only clean up branches whose upstream is gone")

	return cmd
}

type cleanupReason int

const (
	reasonMerged cleanupReason = iota
	reasonGone
)

type candidate struct {
	name   string
	reason cleanupReason
}

// findCleanupCandidates gathers branches safe to delete, deduplicating
// between "merged" and "gone" (if a branch qualifies as both, prefer merged).
func findCleanupCandidates(g *git.Runner, base, current string, protected map[string]bool, onlyGone bool) ([]candidate, error) {
	all, err := g.LocalBranches()
	if err != nil {
		return nil, err
	}

	seen := make(map[string]bool)
	var result []candidate

	// First pass: branches merged into base.
	if !onlyGone {
		merged, err := g.MergedBranches(base)
		if err != nil {
			return nil, err
		}
		for _, b := range merged {
			if skip(b, current, protected) {
				continue
			}
			result = append(result, candidate{name: b, reason: reasonMerged})
			seen[b] = true
		}
	}

	// Second pass: branches whose upstream is gone.
	for _, b := range all {
		if seen[b] || skip(b, current, protected) {
			continue
		}
		if g.IsBranchGone(b) {
			result = append(result, candidate{name: b, reason: reasonGone})
		}
	}

	return result, nil
}

func skip(branch, current string, protected map[string]bool) bool {
	return branch == current || protected[branch]
}

func formatReason(r cleanupReason) string {
	switch r {
	case reasonMerged:
		return "[merged]"
	case reasonGone:
		return "[gone]"
	}
	return ""
}

func reasonFor(cs []candidate, name string) cleanupReason {
	for _, c := range cs {
		if c.name == name {
			return c.reason
		}
	}
	return reasonMerged
}
