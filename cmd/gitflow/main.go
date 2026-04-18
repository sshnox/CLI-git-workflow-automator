package main

import (
	"fmt"
	"os"

	"github.com/sshnox/gitflow/cmd/gitflow/commands"
)

// Version is injected at build time via ldflags.
var version = "dev"

func main() {
	rootCmd := commands.NewRootCmd(version)
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
