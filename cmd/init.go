package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Create a runtime.yml in the current directory",
	RunE: func(cmd *cobra.Command, args []string) error {
		if _, err := os.Stat("runtime.yml"); err == nil {
			return fmt.Errorf("runtime.yml already exists")
		}

		content := `phpvm: "1"

runtime:
  php: "8.3"

database:
  engine: none

server:
  engine: nginx
  root: public
`
		if err := os.WriteFile("runtime.yml", []byte(content), 0644); err != nil {
			return fmt.Errorf("cannot write runtime.yml: %w", err)
		}

		fmt.Println("Created runtime.yml")
		fmt.Println("Next: run 'phpvm install' then 'phpvm up'")
		return nil
	},
}

func init() {
	rootCmd.AddCommand(initCmd)
}
