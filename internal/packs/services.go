package packs

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/vikrezdev/phpvm/internal/paths"
	"github.com/vikrezdev/phpvm/registry"
)

func InstallNginx(version string, info *registry.BuildInfo, force bool) error {
	return installNginxWithOps(version, info, force, defaultInstallOps())
}

func installNginxWithOps(version string, info *registry.BuildInfo, force bool, ops installOps) error {
	if info == nil {
		return fmt.Errorf("missing build info for Nginx %s", version)
	}
	destDir := paths.ServiceDir("nginx", version)
	err := installWithOps(packInstallSpec{
		label:      fmt.Sprintf("Nginx %s", version),
		tempPrefix: "nginx-" + version,
		destDir:    destDir,
		alreadyErr: fmt.Sprintf("Nginx %s is already installed. Use --force to reinstall.", version),
		url:        info.URL,
		force:      force,
		verify: func(zipPath string) error {
			return ops.verifySHA256(zipPath, info.SHA256)
		},
		prepare: func(stagingDir string) (string, error) {
			topLevel, err := findSingleDir(stagingDir)
			if err != nil {
				topLevel = stagingDir
			}
			if err := validateExecutable(filepath.Join(topLevel, "nginx.exe"), "nginx.exe"); err != nil {
				return "", err
			}
			return topLevel, nil
		},
	}, ops)
	if err != nil {
		return err
	}

	fmt.Printf("Nginx %s installed\n", version)
	return nil
}

func InstallMySQL(version string, info *registry.BuildInfo, force bool) error {
	return installMySQLWithOps(version, info, force, defaultInstallOps())
}

func installMySQLWithOps(version string, info *registry.BuildInfo, force bool, ops installOps) error {
	if info == nil {
		return fmt.Errorf("missing build info for MySQL %s", version)
	}
	destDir := paths.ServiceDir("mysql", version)
	err := installWithOps(packInstallSpec{
		label:      fmt.Sprintf("MySQL %s", version),
		tempPrefix: "mysql-" + version,
		destDir:    destDir,
		alreadyErr: fmt.Sprintf("MySQL %s is already installed. Use --force to reinstall.", version),
		url:        info.URL,
		force:      force,
		verify: func(zipPath string) error {
			if info.SHA256 != "" {
				return ops.verifySHA256(zipPath, info.SHA256)
			}
			return ops.verifyMD5(zipPath, info.MD5)
		},
		prepare: func(stagingDir string) (string, error) {
			topLevel, err := findSingleDir(stagingDir)
			if err != nil {
				topLevel = stagingDir
			}
			if err := validateExecutable(filepath.Join(topLevel, "bin", "mysqld.exe"), "mysqld.exe"); err != nil {
				return "", err
			}
			return topLevel, nil
		},
	}, ops)
	if err != nil {
		return err
	}

	fmt.Printf("MySQL %s installed\n", version)
	return nil
}

func findSingleDir(parent string) (string, error) {
	entries, err := os.ReadDir(parent)
	if err != nil {
		return "", err
	}
	var dirs []string
	for _, entry := range entries {
		if entry.IsDir() {
			dirs = append(dirs, filepath.Join(parent, entry.Name()))
		}
	}
	if len(dirs) != 1 {
		return "", fmt.Errorf("expected one top-level directory, found %d", len(dirs))
	}
	return dirs[0], nil
}
