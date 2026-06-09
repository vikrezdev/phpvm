package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/Vikrez22/phpvm/internal/manifest"
	"github.com/Vikrez22/phpvm/internal/packs"
	"github.com/Vikrez22/phpvm/registry"
	"github.com/spf13/cobra"
)

var installForce bool

var installCmd = &cobra.Command{
	Use:   "install [runtime@version]",
	Short: "Install a runtime pack",
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) == 0 {
			cwd, err := os.Getwd()
			if err != nil {
				return err
			}
			m, err := manifest.Find(cwd)
			if err != nil {
				return err
			}
			return installPHP(m.Runtime.PHP)
		}

		runtime, version, err := parseRuntimeSpec(args[0])
		if err != nil {
			return err
		}
		if runtime != "php" {
			return fmt.Errorf("install currently supports PHP only")
		}
		return installPHP(version)
	},
}

func installPHP(version string) error {
	reg, err := registry.Load()
	if err != nil {
		return err
	}
	exact, info, err := reg.ResolvePHP(version)
	if err != nil {
		return err
	}
	return packs.InstallPHP(exact, info, installForce)
}

func parseRuntimeSpec(spec string) (string, string, error) {
	parts := strings.Split(spec, "@")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", "", fmt.Errorf("runtime must use format runtime@version, for example php@8.3")
	}
	return strings.ToLower(parts[0]), parts[1], nil
}

func init() {
	installCmd.Flags().BoolVar(&installForce, "force", false, "Reinstall if already installed")
	rootCmd.AddCommand(installCmd)
}
