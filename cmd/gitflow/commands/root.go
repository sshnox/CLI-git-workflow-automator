package commands

import (
	"fmt"

	"github.com/spf13/cobra"
)

// NewRootCmd creates the top-level gitflow command and registers subcommands.
func NewRootCmd(version string) *cobra.Command {
	root := &cobra.Command{
		Use:   "gitflow",
		Short: "A friendly git workflow automator",
		Long: `gitflow automates the tedious parts of git: branch cleanup,
interactive rebase helpers, and PR-ready commits with conventional messages.

It respects your existing .gitconfig, aliases, and hooks — gitflow only
wraps git, never replaces it.`,
		Version:       version,
		SilenceUsage:  true,
		SilenceErrors: false,
		RunE: func(cmd *cobra.Command, args []string) error {
			return cmd.Help()
		},
	}

	root.SetVersionTemplate(fmt.Sprintf("gitflow %s\n", version))

	// Register subcommands.
	root.AddCommand(newCommitCmd())
	root.AddCommand(newCleanupCmd())
	root.AddCommand(newRebaseCmd())
	root.AddCommand(newSyncCmd())
	root.AddCommand(newStatusCmd())
	root.AddCommand(newDoctorCmd())

	return root
}
