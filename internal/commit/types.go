// Package commit handles conventional commit message construction.
// Spec: https://www.conventionalcommits.org/en/v1.0.0/
package commit

// Type represents a conventional commit type.
type Type struct {
	Name        string
	Description string
	Emoji       string // optional gitmoji-style prefix
}

// Types is the default set of conventional commit types, in the order they
// are typically shown to users. Order matters: feat and fix go first because
// they are most common and map to semver minor/patch bumps.
var Types = []Type{
	{Name: "feat", Description: "a new feature", Emoji: "✨"},
	{Name: "fix", Description: "a bug fix", Emoji: "🐛"},
	{Name: "docs", Description: "documentation only", Emoji: "📝"},
	{Name: "style", Description: "formatting, no code change", Emoji: "💄"},
	{Name: "refactor", Description: "code change that neither fixes nor adds a feature", Emoji: "♻️"},
	{Name: "perf", Description: "performance improvement", Emoji: "⚡"},
	{Name: "test", Description: "adding or fixing tests", Emoji: "✅"},
	{Name: "build", Description: "build system or dependencies", Emoji: "📦"},
	{Name: "ci", Description: "CI configuration", Emoji: "👷"},
	{Name: "chore", Description: "other changes (e.g. tooling, maintenance)", Emoji: "🔧"},
	{Name: "revert", Description: "revert a previous commit", Emoji: "⏪"},
}

// TypeNames returns just the names, useful for building prompt options.
func TypeNames() []string {
	names := make([]string, len(Types))
	for i, t := range Types {
		names[i] = t.Name
	}
	return names
}

// TypeOptions returns "name: description" strings for a picker.
func TypeOptions() []string {
	opts := make([]string, len(Types))
	for i, t := range Types {
		opts[i] = t.Name + ": " + t.Description
	}
	return opts
}

// TypeFromOption parses "name: description" back to just the name.
func TypeFromOption(option string) string {
	for _, t := range Types {
		if len(option) >= len(t.Name) && option[:len(t.Name)] == t.Name {
			return t.Name
		}
	}
	return option
}
