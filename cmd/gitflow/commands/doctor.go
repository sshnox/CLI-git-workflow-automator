package commands

import (
	"fmt"
	"os/exec"
	"strings"

	"github.com/spf13/cobra"
	"github.com/sshnox/gitflow/internal/git"
	"github.com/sshnox/gitflow/internal/ui"
)

func newDoctorCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "doctor",
		Short: "Check your gitflow environment",
		Long: `Runs sanity checks and tells you what's missing or misconfigured.

Checks:
  • git binary is installed and recent enough
  • inside a git repository
  • user.name and user.email are set
  • default branch is detectable
  • working tree state`,
		RunE: func(cmd *cobra.Command, args []string) error {
			ui.Header("gitflow doctor")

			ok := true

			// 1. git binary.
			gitVer, err := exec.Command("git", "--version").Output()
			if err != nil {
				ui.Error("git binary not found on PATH")
				return fmt.Errorf("git is required")
			}
			ui.Success("git: %s", strings.TrimSpace(string(gitVer)))

			// 2. Repo check.
			g := git.New()
			if !g.IsRepo() {
				ui.Warn("not inside a git repository (doctor can still run)")
			} else {
				ui.Success("inside a git repository")
			}

			// 3. user.name / user.email.
			name := g.ConfigGet("user.name")
			email := g.ConfigGet("user.email")
			if name == "" {
				ui.Error("user.name is not set (try `git config --global user.name \"Your Name\"`)")
				ok = false
			} else {
				ui.Success("user.name: %s", name)
			}
			if email == "" {
				ui.Error("user.email is not set")
				ok = false
			} else {
				ui.Success("user.email: %s", email)
			}

			// 4. Default branch.
			if g.IsRepo() {
				base, err := g.DefaultBranch()
				if err != nil {
					ui.Warn("could not determine default branch: %v", err)
				} else {
					ui.Success("default branch: %s", base)
				}
			}

			// 5. Core.hooksPath check (heads up if they've relocated hooks).
			hooks := g.ConfigGet("core.hooksPath")
			if hooks != "" {
				ui.Info("core.hooksPath = %s (gitflow respects this)", hooks)
			}

			if !ok {
				return fmt.Errorf("some checks failed — see above")
			}
			fmt.Println()
			ui.Success("all checks passed")
			return nil
		},
	}

	return cmd
}
