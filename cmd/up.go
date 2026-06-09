package cmd

import (
	"fmt"

	"github.com/Vikrez22/phpvm/internal/injector"
	"github.com/spf13/cobra"
)

var upOpenShell bool

var upCmd = &cobra.Command{
	Use:   "up",
	Short: "Start the project environment",
	RunE: func(cmd *cobra.Command, args []string) error {
		m, rt, err := prepareRuntime()
		if err != nil {
			return err
		}
		if err := ensureProjectStateDir(m.ProjectRoot); err != nil {
			return err
		}
		if err := markActive(m.ProjectRoot, rt.PHPVersion); err != nil {
			return err
		}
		fmt.Printf("phpvm - starting environment for %s\n\n", projectDisplayName(m))
		fmt.Printf("PHP %s (NTS x64)\n", rt.PHPVersion)
		fmt.Println("Environment injected")
		if !upOpenShell {
			return nil
		}
		fmt.Println("Type 'exit' to leave the activated shell.")
		return injector.SpawnShell(rt, "")
	},
}

func init() {
	upCmd.Flags().BoolVar(&upOpenShell, "shell", true, "Open an activated shell")
	rootCmd.AddCommand(upCmd)
}
