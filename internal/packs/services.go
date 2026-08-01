package packs

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/Vikrez22/phpvm/internal/downloader"
	"github.com/Vikrez22/phpvm/internal/paths"
	"github.com/Vikrez22/phpvm/registry"
)

func InstallNginx(version string, info *registry.BuildInfo, force bool) error {
	destDir := paths.ServiceDir("nginx", version)
	if _, err := os.Stat(destDir); err == nil {
		if !force {
			return fmt.Errorf("Nginx %s is already installed. Use --force to reinstall.", version)
		}
		if err := os.RemoveAll(destDir); err != nil {
			return fmt.Errorf("cannot remove existing Nginx %s: %w", version, err)
		}
	}

	fmt.Printf("Installing Nginx %s...\n", version)
	zipPath, err := downloader.Download(info.URL, downloader.TempDownloadDir(), filepath.Base(info.URL))
	if err != nil {
		return err
	}

	fmt.Print("Verifying checksum... ")
	if err := downloader.VerifySHA256(zipPath, info.SHA256); err != nil {
		_ = os.Remove(zipPath)
		return err
	}
	fmt.Println("ok")

	stagingDir := filepath.Join(os.TempDir(), "phpvm", "staging", "nginx-"+version)
	_ = os.RemoveAll(stagingDir)
	if err := extractZip(zipPath, stagingDir); err != nil {
		return fmt.Errorf("extraction failed: %w", err)
	}

	topLevel, err := findSingleDir(stagingDir)
	if err != nil {
		topLevel = stagingDir
	}

	if err := os.MkdirAll(filepath.Dir(destDir), 0755); err != nil {
		return err
	}
	if err := os.Rename(topLevel, destDir); err != nil {
		return fmt.Errorf("cannot install Nginx: %w", err)
	}
	_ = os.RemoveAll(stagingDir)
	_ = os.Remove(zipPath)

	fmt.Printf("Nginx %s installed\n", version)
	return nil
}

func InstallMySQL(version string, info *registry.BuildInfo, force bool) error {
	destDir := paths.ServiceDir("mysql", version)
	if _, err := os.Stat(destDir); err == nil {
		if !force {
			return fmt.Errorf("MySQL %s is already installed. Use --force to reinstall.", version)
		}
		if err := os.RemoveAll(destDir); err != nil {
			return fmt.Errorf("cannot remove existing MySQL %s: %w", version, err)
		}
	}

	fmt.Printf("Installing MySQL %s...\n", version)
	zipPath, err := downloader.Download(info.URL, downloader.TempDownloadDir(), filepath.Base(info.URL))
	if err != nil {
		return err
	}

	fmt.Print("Verifying checksum... ")
	if info.SHA256 != "" {
		err = downloader.VerifySHA256(zipPath, info.SHA256)
	} else {
		err = downloader.VerifyMD5(zipPath, info.MD5)
	}
	if err != nil {
		_ = os.Remove(zipPath)
		return err
	}
	fmt.Println("ok")

	stagingDir := filepath.Join(os.TempDir(), "phpvm", "staging", "mysql-"+version)
	_ = os.RemoveAll(stagingDir)
	if err := extractZip(zipPath, stagingDir); err != nil {
		return fmt.Errorf("extraction failed: %w", err)
	}

	topLevel, err := findSingleDir(stagingDir)
	if err != nil {
		topLevel = stagingDir
	}

	if err := os.MkdirAll(filepath.Dir(destDir), 0755); err != nil {
		return err
	}
	if err := os.Rename(topLevel, destDir); err != nil {
		return fmt.Errorf("cannot install MySQL: %w", err)
	}
	_ = os.RemoveAll(stagingDir)
	_ = os.Remove(zipPath)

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
