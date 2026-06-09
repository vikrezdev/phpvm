package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/Vikrez22/phpvm/internal/paths"
	"github.com/Vikrez22/phpvm/internal/resolver"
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
		if runtimeName != "php" {
			return fmt.Errorf("uninstall currently supports PHP only")
		}
		rt, err := resolver.ResolvePHP(version)
		if err != nil {
			fmt.Printf("PHP %s is not installed.\n", version)
			return nil
		}
		if !uninstallYes {
			fmt.Printf("Remove PHP %s? [y/N] ", rt.PHPVersion)
			reader := bufio.NewReader(os.Stdin)
			answer, _ := reader.ReadString('\n')
			if !strings.HasPrefix(strings.ToLower(strings.TrimSpace(answer)), "y") {
				fmt.Println("Cancelled.")
				return nil
			}
		}
		if err := os.RemoveAll(paths.PHPDir(rt.PHPVersion)); err != nil {
			return fmt.Errorf("cannot remove PHP %s: %w", rt.PHPVersion, err)
		}
		fmt.Printf("Removed PHP %s\n", rt.PHPVersion)
		return nil
	},
}

func init() {
	uninstallCmd.Flags().BoolVarP(&uninstallYes, "yes", "y", false, "Skip confirmation")
	rootCmd.AddCommand(uninstallCmd)
}
