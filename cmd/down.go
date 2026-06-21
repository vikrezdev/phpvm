package cmd

import (
	"fmt"
	"os"

	"github.com/Vikrez22/phpvm/internal/manifest"
	"github.com/Vikrez22/phpvm/internal/resolver"
	"github.com/Vikrez22/phpvm/internal/state"
	"github.com/Vikrez22/phpvm/internal/supervisor"
	"github.com/spf13/cobra"
)

var downCmd = &cobra.Command{
	Use:   "down",
	Short: "Stop all services for the current project",
	RunE: func(cmd *cobra.Command, args []string) error {
		cwd, err := os.Getwd()
		if err != nil {
			return err
		}
		m, err := manifest.Find(cwd)
		if err != nil {
			return err
		}
		ps, err := state.Load(m.ProjectRoot)
		if err != nil {
			return err
		}
		rt, _ := resolver.ResolveFromManifest(m)
		sup := supervisor.New(m, rt, ps)
		statuses, err := sup.Down()
		if err != nil {
			return err
		}
		if len(statuses) == 0 {
			fmt.Println("No running services for this project.")
			return nil
		}
		for _, status := range statuses {
			if status.Error != "" {
				fmt.Printf("%s: %s\n", status.Name, status.Error)
			} else {
				fmt.Printf("%s stopped\n", status.Name)
			}
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(downCmd)
}
