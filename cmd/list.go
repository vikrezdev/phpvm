package cmd

import (
	"fmt"

	"github.com/Vikrez22/phpvm/internal/resolver"
	"github.com/Vikrez22/phpvm/registry"
	"github.com/spf13/cobra"
)

var listAvailable bool

var listCmd = &cobra.Command{
	Use:   "list [runtime]",
	Short: "List installed runtimes",
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		runtime := "php"
		if len(args) == 1 {
			runtime = args[0]
		}

		if listAvailable {
			if runtime != "php" {
				return fmt.Errorf("available registry listing currently supports php only")
			}
			reg, err := registry.Load()
			if err != nil {
				return err
			}
			versions := reg.AvailablePHP()
			if len(versions) == 0 {
				fmt.Println("No PHP versions available in registry.")
				return nil
			}
			fmt.Println("Available PHP runtimes:")
			for _, version := range versions {
				fmt.Printf("  %s\n", version)
			}
			return nil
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
	listCmd.Flags().BoolVar(&listAvailable, "available", false, "List available versions from registry")
	rootCmd.AddCommand(listCmd)
}
