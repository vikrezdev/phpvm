package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/vikrezdev/phpvm/internal/paths"
	"github.com/vikrezdev/phpvm/internal/resolver"
	"github.com/spf13/cobra"
)

var uninstallYes bool

var uninstallCmd = &cobra.Command{
	Use:   "uninstall <runtime@version>",
	Short: "Remove an installed runtime pack",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		runtimeName, version, err := parseRuntimeSpec(args[0])
		if err != nil {
			return err
		}
		installedVersion := version
		targetDir := ""
		switch runtimeName {
		case "php":
			rt, err := resolver.ResolvePHP(version)
			if err != nil {
				fmt.Printf("PHP %s is not installed.\n", version)
				return nil
			}
			installedVersion = rt.PHPVersion
			targetDir = paths.PHPDir(installedVersion)
		case "nginx", "mysql":
			versions, err := installedVersions(runtimeName)
			if err != nil {
				return err
			}
			for _, candidate := range versions {
				if candidate == version || strings.HasPrefix(candidate, version+".") {
					installedVersion = candidate
					targetDir = paths.ServiceDir(runtimeName, candidate)
					break
				}
			}
			if targetDir == "" {
				fmt.Printf("%s %s is not installed.\n", runtimeName, version)
				return nil
			}
		default:
			return fmt.Errorf("uninstall currently supports php, nginx, and mysql")
		}
		if !uninstallYes {
			fmt.Printf("Remove %s %s? [y/N] ", runtimeName, installedVersion)
			reader := bufio.NewReader(os.Stdin)
			answer, _ := reader.ReadString('\n')
			if !strings.HasPrefix(strings.ToLower(strings.TrimSpace(answer)), "y") {
				fmt.Println("Cancelled.")
				return nil
			}
		}
		if err := os.RemoveAll(targetDir); err != nil {
			return fmt.Errorf("cannot remove %s %s: %w", runtimeName, installedVersion, err)
		}
		fmt.Printf("Removed %s %s\n", runtimeName, installedVersion)
		return nil
	},
}

func init() {
	uninstallCmd.Flags().BoolVarP(&uninstallYes, "yes", "y", false, "Skip confirmation")
	rootCmd.AddCommand(uninstallCmd)
}
