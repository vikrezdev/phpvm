package cmd

import (
	"fmt"

	"github.com/vikrezdev/phpvm/internal/injector"
	"github.com/spf13/cobra"
)

var shellName string

var shellCmd = &cobra.Command{
	Use:   "shell",
	Short: "Open a new shell with the project runtime activated",
	RunE: func(cmd *cobra.Command, args []string) error {
		m, rt, err := prepareRuntime()
		if err != nil {
			return err
		}
		if err := markActive(m.ProjectRoot, rt.PHPVersion); err != nil {
			return err
		}
		fmt.Printf("Activating PHP %s for %s...\n", rt.PHPVersion, projectDisplayName(m))
		return injector.SpawnShell(rt, shellName)
	},
}

func init() {
	shellCmd.Flags().Bool("cmd", false, "Force cmd.exe as shell")
	shellCmd.Flags().Bool("powershell", false, "Force PowerShell as shell")
	shellCmd.PreRun = func(cmd *cobra.Command, args []string) {
		if forced, _ := cmd.Flags().GetBool("cmd"); forced {
			shellName = "cmd.exe"
		}
		if forced, _ := cmd.Flags().GetBool("powershell"); forced {
			shellName = "powershell.exe"
		}
	}
	rootCmd.AddCommand(shellCmd)
}
