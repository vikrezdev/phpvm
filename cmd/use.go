package cmd

import (
	"fmt"
	"os"
	"regexp"

	"github.com/vikrezdev/phpvm/internal/manifest"
	"github.com/vikrezdev/phpvm/internal/resolver"
	"github.com/spf13/cobra"
)

var useCmd = &cobra.Command{
	Use:   "use <version>",
	Short: "Switch PHP version for the current project",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		version := args[0]
		cwd, err := os.Getwd()
		if err != nil {
			return err
		}
		m, err := manifest.Find(cwd)
		if err != nil {
			return err
		}
		oldVersion := m.Runtime.PHP
		if err := updateManifestPHPVersion(m.FilePath, version); err != nil {
			return fmt.Errorf("cannot update runtime.yml: %w", err)
		}
		fmt.Printf("Updated runtime.yml: PHP %s -> %s\n", oldVersion, version)

		if _, err := resolver.ResolvePHP(version); err != nil {
			fmt.Printf("PHP %s is not installed yet.\n", version)
			fmt.Printf("Run: phpvm install php@%s\n", version)
		}
		return nil
	},
}

func updateManifestPHPVersion(filePath, version string) error {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return err
	}
	re := regexp.MustCompile(`(?m)^(\s*php:\s*)(?:"[^"]+"|[^\s#]+)`)
	updated := re.ReplaceAllString(string(data), `${1}"`+version+`"`)
	if updated == string(data) {
		return fmt.Errorf("runtime.php field not found")
	}
	return os.WriteFile(filePath, []byte(updated), 0644)
}

func init() {
	rootCmd.AddCommand(useCmd)
}
