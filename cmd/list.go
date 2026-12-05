package cmd

import (
	"fmt"
	"os"

	"github.com/vikrezdev/phpvm/internal/paths"
	"github.com/vikrezdev/phpvm/internal/resolver"
	"github.com/vikrezdev/phpvm/registry"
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
			reg, err := registry.Load()
			if err != nil {
				return err
			}
			var versions []string
			switch runtime {
			case "php":
				versions = reg.AvailablePHP()
			case "nginx":
				versions = reg.AvailableNginx()
			case "mysql":
				versions = reg.AvailableMySQL()
			default:
				return fmt.Errorf("available registry listing currently supports php, nginx, and mysql")
			}
			if len(versions) == 0 {
				fmt.Printf("No %s versions available in registry.\n", runtime)
				return nil
			}
			fmt.Printf("Available %s runtimes:\n", runtime)
			for _, version := range versions {
				fmt.Printf("  %s\n", version)
			}
			return nil
		}

		versions, err := installedVersions(runtime)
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

func installedVersions(runtime string) ([]string, error) {
	if runtime == "php" {
		return resolver.InstalledVersions(runtime)
	}
	entries, err := os.ReadDir(paths.ServicesDir(runtime))
	if err != nil {
		if os.IsNotExist(err) {
			return []string{}, nil
		}
		return nil, err
	}
	var versions []string
	for _, entry := range entries {
		if entry.IsDir() {
			versions = append(versions, entry.Name())
		}
	}
	return versions, nil
}

func init() {
	listCmd.Flags().BoolVar(&listAvailable, "available", false, "List available versions from registry")
	rootCmd.AddCommand(listCmd)
}
