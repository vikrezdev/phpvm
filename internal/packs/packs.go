package packs

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Vikrez22/phpvm/internal/downloader"
	"github.com/Vikrez22/phpvm/internal/paths"
	"github.com/Vikrez22/phpvm/registry"
)

type PackMetadata struct {
	Version             string    `json:"version"`
	VersionMinor        string    `json:"version_minor"`
	Architecture        string    `json:"architecture"`
	ThreadSafety        string    `json:"thread_safety"`
	InstalledAt         time.Time `json:"installed_at"`
	SourceURL           string    `json:"source_url"`
	ChecksumSHA256      string    `json:"checksum_sha256"`
	ExtensionsAvailable []string  `json:"extensions_available"`
	ExtensionsEnabled   []string  `json:"extensions_enabled"`
	PHPVMSchema         int       `json:"phpvm_schema"`
}

func InstallPHP(version string, info *registry.BuildInfo, force bool) error {
	destDir := paths.PHPDir(version)
	if _, err := os.Stat(destDir); err == nil {
		if !force {
			return fmt.Errorf("PHP %s is already installed. Use --force to reinstall.", version)
		}
		if err := os.RemoveAll(destDir); err != nil {
			return fmt.Errorf("cannot remove existing PHP %s pack: %w", version, err)
		}
	}

	fmt.Printf("Installing PHP %s (NTS x64)...\n", version)
	filename := filepath.Base(info.URL)
	zipPath, err := downloader.Download(info.URL, downloader.TempDownloadDir(), filename)
	if err != nil {
		return err
	}

	fmt.Print("Verifying checksum... ")
	if err := downloader.VerifySHA256(zipPath, info.SHA256); err != nil {
		_ = os.Remove(zipPath)
		return err
	}
	fmt.Println("ok")

	stagingDir := filepath.Join(os.TempDir(), "phpvm", "staging", "php-"+version)
	_ = os.RemoveAll(stagingDir)
	if err := extractZip(zipPath, stagingDir); err != nil {
		return fmt.Errorf("extraction failed: %w", err)
	}

	if err := normalizePHPZipRoot(stagingDir); err != nil {
		return err
	}
	if err := writeDefaultPHPIni(stagingDir); err != nil {
		return err
	}
	if err := writePackJSON(stagingDir, version, info); err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(destDir), 0755); err != nil {
		return err
	}
	if err := os.Rename(stagingDir, destDir); err != nil {
		return fmt.Errorf("cannot move PHP pack into place: %w", err)
	}

	fmt.Printf("PHP %s installed\n", version)
	fmt.Println("Run 'phpvm up' to start your environment.")
	return nil
}

func Installed(runtime, version string) bool {
	_, err := os.Stat(paths.RuntimeDir(runtime, version))
	return err == nil
}

func extractZip(zipPath, destDir string) error {
	reader, err := zip.OpenReader(zipPath)
	if err != nil {
		return err
	}
	defer reader.Close()

	for _, file := range reader.File {
		target, err := safeZipPath(destDir, file.Name)
		if err != nil {
			return err
		}
		if file.FileInfo().IsDir() {
			if err := os.MkdirAll(target, 0755); err != nil {
				return err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
			return err
		}
		src, err := file.Open()
		if err != nil {
			return err
		}
		dst, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, file.Mode())
		if err != nil {
			src.Close()
			return err
		}
		_, copyErr := io.Copy(dst, src)
		closeErr := dst.Close()
		src.Close()
		if copyErr != nil {
			return copyErr
		}
		if closeErr != nil {
			return closeErr
		}
	}
	return nil
}

func safeZipPath(destDir, name string) (string, error) {
	target := filepath.Join(destDir, name)
	cleanDest, err := filepath.Abs(destDir)
	if err != nil {
		return "", err
	}
	cleanTarget, err := filepath.Abs(target)
	if err != nil {
		return "", err
	}
	if cleanTarget != cleanDest && !strings.HasPrefix(cleanTarget, cleanDest+string(os.PathSeparator)) {
		return "", fmt.Errorf("zip entry escapes destination: %s", name)
	}
	return cleanTarget, nil
}

func normalizePHPZipRoot(stagingDir string) error {
	entries, err := os.ReadDir(stagingDir)
	if err != nil {
		return err
	}
	if len(entries) == 1 && entries[0].IsDir() {
		nested := filepath.Join(stagingDir, entries[0].Name())
		nestedEntries, err := os.ReadDir(nested)
		if err != nil {
			return err
		}
		for _, entry := range nestedEntries {
			if err := os.Rename(filepath.Join(nested, entry.Name()), filepath.Join(stagingDir, entry.Name())); err != nil {
				return err
			}
		}
		if err := os.Remove(nested); err != nil {
			return err
		}
		return movePHPBinariesToBin(stagingDir)
	}
	return movePHPBinariesToBin(stagingDir)
}

func movePHPBinariesToBin(stagingDir string) error {
	binDir := filepath.Join(stagingDir, "bin")
	if err := os.MkdirAll(binDir, 0755); err != nil {
		return err
	}
	entries, err := os.ReadDir(stagingDir)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		ext := strings.ToLower(filepath.Ext(name))
		if ext != ".exe" && ext != ".dll" {
			continue
		}
		if err := os.Rename(filepath.Join(stagingDir, name), filepath.Join(binDir, name)); err != nil {
			return err
		}
	}
	return nil
}

func writeDefaultPHPIni(dir string) error {
	src := filepath.Join(dir, "php.ini-development")
	if _, err := os.Stat(src); os.IsNotExist(err) {
		src = filepath.Join(dir, "php.ini-production")
	}
	content := []byte("; Generated by phpvm\n")
	if data, err := os.ReadFile(src); err == nil {
		content = data
	}
	if err := os.WriteFile(filepath.Join(dir, "php.ini.default"), content, 0644); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "php.ini"), content, 0644)
}

func writePackJSON(dir, version string, info *registry.BuildInfo) error {
	metadata := PackMetadata{
		Version:             version,
		VersionMinor:        minorVersion(version),
		Architecture:        "x64",
		ThreadSafety:        "nts",
		InstalledAt:         time.Now().UTC(),
		SourceURL:           info.URL,
		ChecksumSHA256:      info.SHA256,
		ExtensionsAvailable: listExtensions(filepath.Join(dir, "ext")),
		ExtensionsEnabled:   []string{"curl", "mbstring", "openssl", "pdo_mysql"},
		PHPVMSchema:         1,
	}
	data, err := json.MarshalIndent(metadata, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "pack.json"), data, 0644)
}

func listExtensions(extDir string) []string {
	entries, err := os.ReadDir(extDir)
	if err != nil {
		return []string{}
	}
	extensions := []string{}
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasPrefix(name, "php_") || !strings.HasSuffix(name, ".dll") {
			continue
		}
		extensions = append(extensions, strings.TrimSuffix(strings.TrimPrefix(name, "php_"), ".dll"))
	}
	return extensions
}

func minorVersion(version string) string {
	parts := strings.Split(version, ".")
	if len(parts) < 2 {
		return version
	}
	return parts[0] + "." + parts[1]
}
