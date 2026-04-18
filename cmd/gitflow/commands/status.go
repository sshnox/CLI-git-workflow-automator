package commands

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/sshnox/gitflow/internal/git"
	"github.com/sshnox/gitflow/internal/ui"
)

func newStatusCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "status",
		Short: "Show an enhanced branch status summary",
		Long: `A concise summary of where you are: current branch, upstream sync state,
staged vs unstaged changes, and quick suggestions.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			g := git.New()
			if !g.IsRepo() {
				return fmt.Errorf("not inside a git repository")
			}

			current, err := g.CurrentBranch()
			if err != nil {
				return err
			}
			base, _ := g.DefaultBranch()

			ui.Header("gitflow status")

			if current == "" {
				ui.Warn("detached HEAD")
			} else {
				fmt.Fprintf(os.Stderr, "  branch:  %s", current)
				if current == base {
					fmt.Fprint(os.Stderr, "  (default)")
				}
				fmt.Fprintln(os.Stderr)
			}

			if current != "" && g.BranchHasUpstream(current) {
				ahead, behind, err := g.AheadBehind(current)
				if err == nil {
					switch {
					case ahead == 0 && behind == 0:
						fmt.Fprintln(os.Stderr, "  sync:    up to date with upstream")
					case ahead > 0 && behind == 0:
						fmt.Fprintf(os.Stderr, "  sync:    %d ahead of upstream\n", ahead)
					case behind > 0 && ahead == 0:
						fmt.Fprintf(os.Stderr, "  sync:    %d behind upstream (run `gitflow sync`)\n", behind)
					default:
						fmt.Fprintf(os.Stderr, "  sync:    diverged (%d ahead, %d behind)\n", ahead, behind)
					}
				}
			} else if current != "" {
				fmt.Fprintln(os.Stderr, "  sync:    no upstream set")
			}

			staged, _ := g.HasStagedChanges()
			unstaged, _ := g.HasUnstagedChanges()

			switch {
			case staged && unstaged:
				fmt.Fprintln(os.Stderr, "  changes: staged + unstaged")
			case staged:
				fmt.Fprintln(os.Stderr, "  changes: staged (run `gitflow commit`)")
			case unstaged:
				fmt.Fprintln(os.Stderr, "  changes: unstaged")
			default:
				fmt.Fprintln(os.Stderr, "  changes: clean")
			}

			if staged {
				files, _ := g.StagedFiles()
				if len(files) > 0 {
					fmt.Fprintln(os.Stderr, "\n  staged files:")
					for _, f := range files {
						fmt.Fprintf(os.Stderr, "    · %s\n", f)
					}
				}
			}

			return nil
		},
	}

	return cmd
}
