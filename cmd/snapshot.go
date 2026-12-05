package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/vikrezdev/phpvm/internal/manifest"
	"github.com/vikrezdev/phpvm/internal/paths"
	"github.com/vikrezdev/phpvm/internal/resolver"
	"github.com/spf13/cobra"
)

var snapshotCmd = &cobra.Command{
	Use:   "snapshot [name]",
	Short: "Save a snapshot of the current environment",
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cwd, err := os.Getwd()
		if err != nil {
			return err
		}
		m, err := manifest.Find(cwd)
		if err != nil {
			return err
		}
		rt, err := resolver.ResolvePHP(m.Runtime.PHP)
		if err != nil {
			return err
		}
		name := "snapshot-" + time.Now().Format("2006-01-02-150405")
		if len(args) == 1 {
			name = args[0]
		}
		snapshotDir := filepath.Join(paths.ProjectStateDir(m.ProjectRoot), "snapshots")
		if err := os.MkdirAll(snapshotDir, 0755); err != nil {
			return err
		}
		path := filepath.Join(snapshotDir, name+".yml")
		lines := []string{
			"# phpvm snapshot",
			"# Created: " + time.Now().Format(time.RFC3339),
			"# Project: " + projectDisplayName(m),
			"",
			`phpvm: "1"`,
			"snapshot:",
			"  name: " + name,
			"  created_at: " + time.Now().Format(time.RFC3339),
			"",
			"runtime:",
			fmt.Sprintf(`  php: "%s"`, rt.PHPVersion),
		}
		if len(m.Extensions) > 0 {
			lines = append(lines, "", "extensions:")
			for _, ext := range m.Extensions {
				lines = append(lines, "  - "+ext)
			}
		}
		if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0644); err != nil {
			return fmt.Errorf("cannot write snapshot: %w", err)
		}
		fmt.Printf("Snapshot saved: .phpvm/snapshots/%s.yml\n", name)
		fmt.Printf("PHP: %s\n", rt.PHPVersion)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(snapshotCmd)
}
