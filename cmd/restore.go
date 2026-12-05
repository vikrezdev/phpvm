package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/vikrezdev/phpvm/internal/manifest"
	"github.com/vikrezdev/phpvm/internal/paths"
	"github.com/spf13/cobra"
)

var restoreCmd = &cobra.Command{
	Use:   "restore <name>",
	Short: "Restore environment from a snapshot",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cwd, err := os.Getwd()
		if err != nil {
			return err
		}
		m, err := manifest.Find(cwd)
		if err != nil {
			return err
		}
		name := args[0]
		snapshotPath := filepath.Join(paths.ProjectStateDir(m.ProjectRoot), "snapshots", name+".yml")
		if _, err := os.Stat(snapshotPath); err != nil {
			return fmt.Errorf("snapshot not found: %s", name)
		}
		snap, err := manifest.ParseFile(snapshotPath)
		if err != nil {
			return err
		}
		if err := updateManifestPHPVersion(m.FilePath, snap.Runtime.PHP); err != nil {
			return err
		}
		fmt.Printf("Restored snapshot %s: PHP %s\n", name, snap.Runtime.PHP)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(restoreCmd)
}
