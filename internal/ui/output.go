// Package ui centralizes our colored/prefixed output so the rest of the
// codebase doesn't need to know about terminal detection or color libraries.
package ui

import (
	"fmt"
	"os"

	"github.com/fatih/color"
)

var (
	successColor = color.New(color.FgGreen, color.Bold)
	errorColor   = color.New(color.FgRed, color.Bold)
	warnColor    = color.New(color.FgYellow, color.Bold)
	infoColor    = color.New(color.FgCyan)
	dimColor     = color.New(color.Faint)
)

// Success prints a green checkmark line.
func Success(format string, args ...interface{}) {
	successColor.Fprint(os.Stderr, "✓ ")
	fmt.Fprintf(os.Stderr, format+"\n", args...)
}

// Error prints a red error line. Goes to stderr so it doesn't pollute pipes.
func Error(format string, args ...interface{}) {
	errorColor.Fprint(os.Stderr, "✗ ")
	fmt.Fprintf(os.Stderr, format+"\n", args...)
}

// Warn prints a yellow warning line.
func Warn(format string, args ...interface{}) {
	warnColor.Fprint(os.Stderr, "! ")
	fmt.Fprintf(os.Stderr, format+"\n", args...)
}

// Info prints an informational line in cyan.
func Info(format string, args ...interface{}) {
	infoColor.Fprint(os.Stderr, "→ ")
	fmt.Fprintf(os.Stderr, format+"\n", args...)
}

// Dim prints faint secondary text. Good for hints.
func Dim(format string, args ...interface{}) {
	dimColor.Fprintf(os.Stderr, format+"\n", args...)
}

// Header prints a bold title with underline.
func Header(text string) {
	bold := color.New(color.Bold)
	bold.Fprintln(os.Stderr, text)
	dimColor.Fprintln(os.Stderr, "─────────────────────")
}
