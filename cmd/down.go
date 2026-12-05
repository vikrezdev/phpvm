package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/vikrezdev/phpvm/internal/manifest"
	"github.com/vikrezdev/phpvm/internal/resolver"
	"github.com/vikrezdev/phpvm/internal/state"
	"github.com/vikrezdev/phpvm/internal/supervisor"
	"github.com/spf13/cobra"
)

var downAll bool

var downCmd = &cobra.Command{
	Use:   "down",
	Short: "Stop all services for the current project",
	RunE: func(cmd *cobra.Command, args []string) error {
		if downAll {
			return runDownAll()
		}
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
	downCmd.Flags().BoolVar(&downAll, "all", false, "Stop all phpvm environments under the current directory")
	rootCmd.AddCommand(downCmd)
}

func runDownAll() error {
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	var stateFiles []string
	if err := filepath.WalkDir(cwd, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if entry.IsDir() && entry.Name() == ".git" {
			return filepath.SkipDir
		}
		if !entry.IsDir() && filepath.Base(path) == "state.json" && filepath.Base(filepath.Dir(path)) == ".phpvm" {
			stateFiles = append(stateFiles, path)
		}
		return nil
	}); err != nil {
		return err
	}
	if len(stateFiles) == 0 {
		fmt.Println("No phpvm project states found.")
		return nil
	}
	for _, stateFile := range stateFiles {
		projectRoot := filepath.Dir(filepath.Dir(stateFile))
		ps, err := state.Load(projectRoot)
		if err != nil {
			fmt.Printf("%s: %v\n", projectRoot, err)
			continue
		}
		sup := supervisor.New(&manifest.Manifest{ProjectRoot: projectRoot}, nil, ps)
		statuses, err := sup.Down()
		if err != nil {
			fmt.Printf("%s: %v\n", projectRoot, err)
			continue
		}
		if len(statuses) == 0 {
			continue
		}
		fmt.Printf("%s\n", projectRoot)
		for _, status := range statuses {
			if status.Error != "" {
				fmt.Printf("  %s: %s\n", status.Name, status.Error)
			} else {
				fmt.Printf("  %s stopped\n", status.Name)
			}
		}
	}
	return nil
}
