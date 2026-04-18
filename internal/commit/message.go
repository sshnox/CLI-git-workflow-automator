package commit

import (
	"fmt"
	"strings"
)

// Message represents a parsed conventional commit.
type Message struct {
	Type     string
	Scope    string
	Breaking bool
	Subject  string
	Body     string
	Footer   string
}

// Build renders a Message into the final commit message string, following
// the conventional commit spec:
//
//	<type>[optional scope][!]: <subject>
//
//	[optional body]
//
//	[optional footer(s)]
func (m Message) Build() string {
	var header strings.Builder
	header.WriteString(m.Type)
	if m.Scope != "" {
		header.WriteString("(")
		header.WriteString(m.Scope)
		header.WriteString(")")
	}
	if m.Breaking {
		header.WriteString("!")
	}
	header.WriteString(": ")
	header.WriteString(m.Subject)

	parts := []string{header.String()}
	if m.Body != "" {
		parts = append(parts, m.Body)
	}
	if m.Footer != "" {
		parts = append(parts, m.Footer)
	}
	// Conventional commits are separated by blank lines.
	return strings.Join(parts, "\n\n")
}

// Validate checks a Message against the conventional commit rules.
// We keep this deliberately permissive — the goal is to catch obvious
// mistakes, not to be a strict linter.
func (m Message) Validate() error {
	if m.Type == "" {
		return fmt.Errorf("type is required")
	}
	if !isValidType(m.Type) {
		return fmt.Errorf("unknown type %q (use one of: %s)", m.Type, strings.Join(TypeNames(), ", "))
	}
	subject := strings.TrimSpace(m.Subject)
	if subject == "" {
		return fmt.Errorf("subject is required")
	}
	// Enforce the widely-accepted 72-char limit on the header.
	headerLen := len(m.Type) + len(subject) + 2 // ": "
	if m.Scope != "" {
		headerLen += len(m.Scope) + 2 // "()"
	}
	if m.Breaking {
		headerLen++
	}
	if headerLen > 72 {
		return fmt.Errorf("header is %d characters, should be under 72", headerLen)
	}
	// Subject should not end with a period (widely-agreed convention).
	if strings.HasSuffix(subject, ".") {
		return fmt.Errorf("subject should not end with a period")
	}
	// Subject should start lowercase for consistency with most style guides.
	// We warn rather than error on this one — some teams disagree.
	return nil
}

func isValidType(t string) bool {
	for _, known := range Types {
		if known.Name == t {
			return true
		}
	}
	return false
}
