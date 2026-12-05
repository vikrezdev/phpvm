package cmd

import (
	"github.com/vikrezdev/phpvm/internal/injector"
	"github.com/spf13/cobra"
)

var runCmd = &cobra.Command{
	Use:                "run <command> [args...]",
	Short:              "Run a command in the project environment",
	Args:               cobra.MinimumNArgs(1),
	DisableFlagParsing: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		m, rt, err := prepareRuntime()
		if err != nil {
			return err
		}
		if err := markActive(m.ProjectRoot, rt.PHPVersion); err != nil {
			return err
		}
		return injector.RunCommand(rt, args)
	},
}

func init() {
	rootCmd.AddCommand(runCmd)
}
