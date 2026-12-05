package cmd

import (
	"fmt"
	"os"

	"github.com/vikrezdev/phpvm/internal/manifest"
	"github.com/vikrezdev/phpvm/internal/resolver"
	"github.com/vikrezdev/phpvm/internal/state"
	"github.com/vikrezdev/phpvm/internal/supervisor"
	"github.com/spf13/cobra"
)

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show environment status for current project",
	RunE: func(cmd *cobra.Command, args []string) error {
		cwd, err := os.Getwd()
		if err != nil {
			return err
		}
		m, err := manifest.Find(cwd)
		if err != nil {
			return err
		}
		ps, _ := state.Load(m.ProjectRoot)

		fmt.Printf("Project: %s\n", projectDisplayName(m))
		fmt.Printf("Manifest: %s\n\n", m.FilePath)

		rt, err := resolver.ResolvePHP(m.Runtime.PHP)
		if err != nil {
			fmt.Printf("PHP %s: not installed\n", m.Runtime.PHP)
			fmt.Printf("Fix: phpvm install php@%s\n", m.Runtime.PHP)
		} else {
			fmt.Printf("PHP %s: installed as %s\n", m.Runtime.PHP, rt.PHPVersion)
		}

		if ps.ActivePHP != "" {
			fmt.Printf("Last active: PHP %s\n", ps.ActivePHP)
		}
		if rt != nil {
			statuses := supervisor.New(m, rt, ps).Status()
			if len(statuses) > 0 {
				fmt.Println()
				fmt.Println("Services:")
				for _, status := range statuses {
					stateText := "stopped"
					if status.Running {
						stateText = "running"
					} else {
						stateText = "stale, cleaned"
					}
					if status.URL != "" {
						fmt.Printf("  %s: %s PID %d %s\n", status.Name, stateText, status.PID, status.URL)
					} else {
						fmt.Printf("  %s: %s PID %d\n", status.Name, stateText, status.PID)
					}
				}
			}
		}
		if m.Database != nil && m.Database.Engine != "" && m.Database.Engine != "none" {
			fmt.Printf("Database: %s %s\n", m.Database.Engine, m.Database.Version)
			if port := ps.AllocatedPorts["mysql"]; port != 0 {
				fmt.Printf("DB_HOST=127.0.0.1\n")
				fmt.Printf("DB_PORT=%d\n", port)
				fmt.Printf("DB_USER=root\n")
			}
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(statusCmd)
}
