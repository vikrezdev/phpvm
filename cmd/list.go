package cmd

import (
	"fmt"

	"github.com/Vikrez22/phpvm/internal/resolver"
	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list [runtime]",
	Short: "List installed runtimes",
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		runtime := "php"
		if len(args) == 1 {
			runtime = args[0]
		}

		versions, err := resolver.InstalledVersions(runtime)
		if err != nil {
			return err
		}

		if len(versions) == 0 {
			fmt.Printf("No %s runtimes installed.\n", runtime)
			return nil
		}

		fmt.Printf("Installed %s runtimes:\n", runtime)
		for _, version := range versions {
			fmt.Printf("  %s\n", version)
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(listCmd)
}
