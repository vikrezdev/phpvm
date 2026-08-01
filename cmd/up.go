package cmd

import (
	"fmt"

	"github.com/Vikrez22/phpvm/internal/injector"
	"github.com/Vikrez22/phpvm/internal/state"
	"github.com/Vikrez22/phpvm/internal/supervisor"
	"github.com/spf13/cobra"
)

var upOpenShell bool
var upNoServer bool
var upNoDB bool

var upCmd = &cobra.Command{
	Use:   "up",
	Short: "Start the project environment",
	RunE: func(cmd *cobra.Command, args []string) error {
		m, resolved, err := prepareResolvedRuntime()
		if err != nil {
			return err
		}
		if err := ensureProjectStateDir(m.ProjectRoot); err != nil {
			return err
		}
		if err := markActive(m.ProjectRoot, resolved.PHPVersion); err != nil {
			return err
		}
		fmt.Printf("phpvm - starting environment for %s\n\n", projectDisplayName(m))
		fmt.Printf("PHP %s (NTS x64)\n", resolved.PHPVersion)

		ps, err := state.Load(m.ProjectRoot)
		if err != nil {
			return err
		}
		sup := supervisor.New(m, resolved, ps)
		statuses, err := sup.Up(!upNoServer, !upNoDB)
		if err != nil {
			return err
		}
		for _, status := range statuses {
			if status.Error != "" {
				fmt.Printf("%s: %s\n", status.Name, status.Error)
				continue
			}
			if status.Running {
				if status.URL != "" {
					fmt.Printf("%s running on %s (PID %d)\n", status.Name, status.URL, status.PID)
				} else if status.Port != 0 {
					fmt.Printf("%s running on port %d (PID %d)\n", status.Name, status.Port, status.PID)
				} else {
					fmt.Printf("%s running (PID %d)\n", status.Name, status.PID)
				}
			}
		}
		if upNoDB && m.Database != nil && m.Database.Engine != "" && m.Database.Engine != "none" {
			fmt.Println("Database skipped")
		}
		fmt.Println("Environment injected")
		if !upOpenShell {
			return nil
		}
		fmt.Println("Type 'exit' to leave the activated shell.")
		return injector.SpawnShell(injector.Runtime{
			PHPBinDir:  resolved.PHPBinDir,
			PHPIniPath: resolved.PHPIniPath,
			PHPVersion: resolved.PHPVersion,
			ProjectID:  ps.ProjectHash,
		}, "")
	},
}

func init() {
	upCmd.Flags().BoolVar(&upOpenShell, "shell", true, "Open an activated shell")
	upCmd.Flags().BoolVar(&upNoServer, "no-server", false, "Skip starting web server")
	upCmd.Flags().BoolVar(&upNoDB, "no-db", false, "Skip starting database")
	rootCmd.AddCommand(upCmd)
}
