package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "phpvm",
	Short: "PHP version manager for Windows",
	Long:  "phpvm - per-project PHP runtime orchestration.",
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().Bool("json", false, "Output as JSON")
	rootCmd.PersistentFlags().BoolP("quiet", "q", false, "Suppress output")
	rootCmd.PersistentFlags().Bool("no-color", false, "Disable color")
}
