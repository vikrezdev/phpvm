package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/vikrezdev/phpvm/internal/manifest"
	"github.com/vikrezdev/phpvm/internal/packs"
	"github.com/vikrezdev/phpvm/registry"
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
			if err := installPHP(m.Runtime.PHP); err != nil && !strings.Contains(err.Error(), "already installed") {
				return err
			}
			if m.Server != nil && m.Server.Engine == "nginx" {
				if err := installNginx("1.30"); err != nil && !strings.Contains(err.Error(), "already installed") {
					return err
				}
			}
			if m.Database != nil && m.Database.Engine == "mysql" {
				if err := installMySQL(m.Database.Version); err != nil && !strings.Contains(err.Error(), "already installed") {
					return err
				}
			}
			return nil
		}

		runtime, version, err := parseRuntimeSpec(args[0])
		if err != nil {
			return err
		}
		switch runtime {
		case "php":
			return installPHP(version)
		case "nginx":
			return installNginx(version)
		case "mysql":
			return installMySQL(version)
		default:
			return fmt.Errorf("install currently supports php, nginx, and mysql")
		}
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

func installNginx(version string) error {
	reg, err := registry.Load()
	if err != nil {
		return err
	}
	exact, info, err := reg.ResolveNginx(version)
	if err != nil {
		return err
	}
	return packs.InstallNginx(exact, info, installForce)
}

func installMySQL(version string) error {
	reg, err := registry.Load()
	if err != nil {
		return err
	}
	exact, info, err := reg.ResolveMySQL(version)
	if err != nil {
		return err
	}
	return packs.InstallMySQL(exact, info, installForce)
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
