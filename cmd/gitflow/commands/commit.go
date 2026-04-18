package commands

import (
	"fmt"
	"strings"

	"github.com/AlecAivazis/survey/v2"
	"github.com/spf13/cobra"
	"github.com/sshnox/gitflow/internal/commit"
	"github.com/sshnox/gitflow/internal/git"
	"github.com/sshnox/gitflow/internal/ui"
)

func newCommitCmd() *cobra.Command {
	var (
		nonInteractive bool
		commitType     string
		scope          string
		subject        string
		breaking       bool
		addAll         bool
	)

	cmd := &cobra.Command{
		Use:   "commit",
		Short: "Create a conventional commit interactively",
		Long: `Walks you through building a conventional commit message.

By default gitflow runs in interactive mode and prompts for the commit type,
optional scope, subject line, and an optional body. All pre-commit and
commit-msg hooks are respected.

Examples:
  gitflow commit                          # interactive
  gitflow commit -t feat -s auth -m "add OAuth flow"
  gitflow commit --all                    # stage all modified files first`,
		RunE: func(cmd *cobra.Command, args []string) error {
			g := git.New()
			if !g.IsRepo() {
				return fmt.Errorf("not inside a git repository")
			}

			if addAll {
				if err := g.RunInteractive("add", "-A"); err != nil {
					return fmt.Errorf("git add failed: %w", err)
				}
			}

			// Sanity check: we need *something* staged.
			staged, err := g.HasStagedChanges()
			if err != nil {
				return err
			}
			if !staged {
				unstaged, _ := g.HasUnstagedChanges()
				if unstaged {
					ui.Warn("You have unstaged changes. Run with --all to stage everything,")
					ui.Dim("  or stage files manually with `git add <paths>` first.")
				}
				return fmt.Errorf("no staged changes to commit")
			}

			// Non-interactive path: build from flags only.
			if nonInteractive || subject != "" {
				msg := commit.Message{
					Type:     commitType,
					Scope:    scope,
					Subject:  subject,
					Breaking: breaking,
				}
				if err := msg.Validate(); err != nil {
					return err
				}
				return g.Commit(msg.Build())
			}

			// Interactive path.
			msg, err := promptCommitMessage(commitType, scope, subject, breaking)
			if err != nil {
				return err
			}
			if err := msg.Validate(); err != nil {
				return err
			}

			// Show the final message and confirm before committing.
			ui.Header("Commit preview")
			fmt.Fprintln(cmd.OutOrStderr(), msg.Build())
			fmt.Fprintln(cmd.OutOrStderr())

			confirm := true
			if err := survey.AskOne(&survey.Confirm{
				Message: "Commit with this message?",
				Default: true,
			}, &confirm); err != nil {
				return err
			}
			if !confirm {
				ui.Info("commit cancelled")
				return nil
			}

			if err := g.Commit(msg.Build()); err != nil {
				return err
			}
			ui.Success("committed")
			return nil
		},
	}

	cmd.Flags().BoolVarP(&nonInteractive, "yes", "y", false, "skip prompts, use flags only")
	cmd.Flags().StringVarP(&commitType, "type", "t", "", "commit type (feat, fix, docs, ...)")
	cmd.Flags().StringVarP(&scope, "scope", "s", "", "optional scope")
	cmd.Flags().StringVarP(&subject, "message", "m", "", "commit subject line")
	cmd.Flags().BoolVar(&breaking, "breaking", false, "mark as a breaking change")
	cmd.Flags().BoolVarP(&addAll, "all", "a", false, "stage all tracked files before committing")

	return cmd
}

// promptCommitMessage walks the user through the commit message fields.
// Any pre-filled values (from flags) are used as defaults but can still
// be edited.
func promptCommitMessage(defType, defScope, defSubject string, defBreaking bool) (commit.Message, error) {
	var msg commit.Message

	// 1. Type picker — default to "feat" since it's most common.
	typeDefault := "feat: a new feature"
	if defType != "" {
		for _, opt := range commit.TypeOptions() {
			if strings.HasPrefix(opt, defType+":") {
				typeDefault = opt
				break
			}
		}
	}

	var typeChoice string
	if err := survey.AskOne(&survey.Select{
		Message: "Type of change:",
		Options: commit.TypeOptions(),
		Default: typeDefault,
	}, &typeChoice); err != nil {
		return msg, err
	}
	msg.Type = commit.TypeFromOption(typeChoice)

	// 2. Scope — optional, free-text.
	if err := survey.AskOne(&survey.Input{
		Message: "Scope (optional, e.g. 'auth', 'api'):",
		Default: defScope,
	}, &msg.Scope); err != nil {
		return msg, err
	}
	msg.Scope = strings.TrimSpace(msg.Scope)

	// 3. Subject — required. We validate length here for quick feedback.
	if err := survey.AskOne(&survey.Input{
		Message: "Short subject (imperative, e.g. 'add login button'):",
		Default: defSubject,
	}, &msg.Subject, survey.WithValidator(func(val interface{}) error {
		s, _ := val.(string)
		s = strings.TrimSpace(s)
		if s == "" {
			return fmt.Errorf("subject cannot be empty")
		}
		if strings.HasSuffix(s, ".") {
			return fmt.Errorf("do not end the subject with a period")
		}
		return nil
	})); err != nil {
		return msg, err
	}
	msg.Subject = strings.TrimSpace(msg.Subject)

	// 4. Breaking change?
	if err := survey.AskOne(&survey.Confirm{
		Message: "Is this a breaking change?",
		Default: defBreaking,
	}, &msg.Breaking); err != nil {
		return msg, err
	}

	// 5. Optional body.
	addBody := false
	if err := survey.AskOne(&survey.Confirm{
		Message: "Add a longer body?",
		Default: false,
	}, &addBody); err != nil {
		return msg, err
	}
	if addBody {
		if err := survey.AskOne(&survey.Multiline{
			Message: "Body (why, not what):",
		}, &msg.Body); err != nil {
			return msg, err
		}
		msg.Body = strings.TrimSpace(msg.Body)
	}

	// 6. Optional footer (issue refs, co-authors, etc.).
	if msg.Breaking {
		var desc string
		if err := survey.AskOne(&survey.Input{
			Message: "Describe the breaking change:",
		}, &desc); err != nil {
			return msg, err
		}
		desc = strings.TrimSpace(desc)
		if desc != "" {
			msg.Footer = "BREAKING CHANGE: " + desc
		}
	} else {
		var issueRef string
		if err := survey.AskOne(&survey.Input{
			Message: "Issue reference (optional, e.g. 'Closes #123'):",
		}, &issueRef); err != nil {
			return msg, err
		}
		msg.Footer = strings.TrimSpace(issueRef)
	}

	return msg, nil
}
