package cli

import (
	"errors"

	"github.com/spf13/cobra"
)

// Placeholder error
var ErrNotImplemented = errors.New("not yet implemented")

// Global flags
var (
	flagJSON   bool
	flagConfig string
)

var rootCmd = &cobra.Command{
	Use:           "memory-bank",
	Short:         "Persistent memory for AI agents.",
	SilenceUsage:  true,
	SilenceErrors: true,
}

func init() {
	pf := rootCmd.PersistentFlags()
	pf.BoolVar(&flagJSON, "json", false, "emit NDJSON instead of human output")
	pf.StringVar(&flagConfig, "config", "", "config file path override")
}

func Execute() error {
	return rootCmd.Execute()
}
