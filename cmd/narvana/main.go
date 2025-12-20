// Package main is the entry point for the narvana CLI application.
package main

import (
	"os"

	"github.com/narvanalabs/narvana-cli/internal/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		os.Exit(1)
	}
}
