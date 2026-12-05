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

	"github.com/vikrezdev/phpvm/internal/downloader"
	"github.com/vikrezdev/phpvm/internal/paths"
	"github.com/vikrezdev/phpvm/registry"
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

type installOps struct {
	download     func(url, destDir, filename string) (string, error)
	verifySHA256 func(path, expected string) error
	verifyMD5    func(path, expected string) error
	extractZip   func(zipPath, destDir string) error
	rename       func(oldpath, newpath string) error
	removeAll    func(path string) error
	warnWriter   io.Writer
}

func defaultInstallOps() installOps {
	return installOps{
		download:     downloader.Download,
		verifySHA256: downloader.VerifySHA256,
		verifyMD5:    downloader.VerifyMD5,
		extractZip:   extractZip,
		rename:       os.Rename,
		removeAll:    os.RemoveAll,
		warnWriter:   os.Stderr,
	}
}

func (o installOps) warn(format string, args ...any) {
	w := o.warnWriter
	if w == nil {
		w = os.Stderr
	}
	fmt.Fprintf(w, "Warning: "+format+"\n", args...)
}

type packInstallSpec struct {
	label      string
	tempPrefix string
	destDir    string
	alreadyErr string
	url        string
	verify     func(zipPath string) error
	prepare    func(stagingDir string) (string, error)
	force      bool
}

func InstallPHP(version string, info *registry.BuildInfo, force bool) error {
	return installPHPWithOps(version, info, force, defaultInstallOps())
}

func installPHPWithOps(version string, info *registry.BuildInfo, force bool, ops installOps) error {
	if info == nil {
		return fmt.Errorf("missing build info for PHP %s", version)
	}
	destDir := paths.PHPDir(version)
	err := installWithOps(packInstallSpec{
		label:      fmt.Sprintf("PHP %s", version),
		tempPrefix: "php-" + version,
		destDir:    destDir,
		alreadyErr: fmt.Sprintf("PHP %s is already installed. Use --force to reinstall.", version),
		url:        info.URL,
		force:      force,
		verify: func(zipPath string) error {
			return ops.verifySHA256(zipPath, info.SHA256)
		},
		prepare: func(stagingDir string) (string, error) {
			if err := normalizePHPZipRoot(stagingDir); err != nil {
				return "", err
			}
			if err := writeDefaultPHPIni(stagingDir); err != nil {
				return "", err
			}
			if err := writePackJSON(stagingDir, version, info); err != nil {
				return "", err
			}
			if err := validateExecutable(filepath.Join(stagingDir, "bin", "php.exe"), "php.exe"); err != nil {
				return "", err
			}
			return stagingDir, nil
		},
	}, ops)
	if err != nil {
		return err
	}

	fmt.Printf("PHP %s installed\n", version)
	fmt.Println("Run 'phpvm up' to start your environment.")
	return nil
}

func installWithOps(spec packInstallSpec, ops installOps) (retErr error) {
	if _, err := os.Stat(spec.destDir); err == nil {
		if !spec.force {
			return fmt.Errorf("%s", spec.alreadyErr)
		}
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("cannot inspect existing %s installation: %w", spec.label, err)
	}

	parentDir := filepath.Dir(spec.destDir)
	if err := os.MkdirAll(parentDir, 0755); err != nil {
		return fmt.Errorf("cannot create parent directory for %s: %w", spec.label, err)
	}

	installed := false

	downloadDir, err := os.MkdirTemp(parentDir, ".download-"+spec.tempPrefix+"-*")
	if err != nil {
		return fmt.Errorf("cannot create temporary download directory: %w", err)
	}
	defer func() {
		if rmErr := ops.removeAll(downloadDir); rmErr != nil {
			if installed {
				ops.warn("%s installed, but failed to remove temporary download directory %s: %v", spec.label, downloadDir, rmErr)
			} else if retErr != nil {
				retErr = fmt.Errorf("%w (temporary download cleanup failed for %s: %v)", retErr, downloadDir, rmErr)
			} else {
				retErr = fmt.Errorf("temporary download cleanup failed for %s: %w", downloadDir, rmErr)
			}
		}
	}()

	fmt.Printf("Installing %s...\n", spec.label)
	filename := downloadFilename(spec.url)
	zipPath, err := ops.download(spec.url, downloadDir, filename)
	if err != nil {
		return err
	}

	fmt.Print("Verifying checksum... ")
	if err := spec.verify(zipPath); err != nil {
		return err
	}
	fmt.Println("ok")

	stagingDir, err := os.MkdirTemp(parentDir, ".staging-"+spec.tempPrefix+"-*")
	if err != nil {
		return fmt.Errorf("cannot create staging directory: %w", err)
	}
	defer func() {
		if rmErr := ops.removeAll(stagingDir); rmErr != nil {
			if installed {
				ops.warn("%s installed, but failed to remove staging directory %s: %v", spec.label, stagingDir, rmErr)
			} else if retErr != nil {
				retErr = fmt.Errorf("%w (staging cleanup failed for %s: %v)", retErr, stagingDir, rmErr)
			} else {
				retErr = fmt.Errorf("staging cleanup failed for %s: %w", stagingDir, rmErr)
			}
		}
	}()

	if err := ops.extractZip(zipPath, stagingDir); err != nil {
		return fmt.Errorf("extraction failed: %w", err)
	}

	preparedDir, err := spec.prepare(stagingDir)
	if err != nil {
		return err
	}

	if err := commitInstall(spec.label, spec.tempPrefix, preparedDir, spec.destDir, spec.alreadyErr, spec.force, ops); err != nil {
		return err
	}
	installed = true
	return nil
}

func commitInstall(label, tempPrefix, preparedDir, destDir, alreadyErr string, force bool, ops installOps) error {
	_, statErr := os.Stat(destDir)
	if statErr != nil && !os.IsNotExist(statErr) {
		return fmt.Errorf("cannot inspect %s destination: %w", label, statErr)
	}
	exists := statErr == nil
	if exists && !force {
		return fmt.Errorf("%s", alreadyErr)
	}

	if !exists {
		if err := ops.rename(preparedDir, destDir); err != nil {
			return fmt.Errorf("cannot move %s into place: %w", label, err)
		}
		return nil
	}

	parentDir := filepath.Dir(destDir)
	backupParent, err := os.MkdirTemp(parentDir, ".backup-"+tempPrefix+"-*")
	if err != nil {
		return fmt.Errorf("cannot create backup directory for %s: %w", label, err)
	}
	backupDir := filepath.Join(backupParent, filepath.Base(destDir))

	if err := ops.rename(destDir, backupDir); err != nil {
		if rmErr := ops.removeAll(backupParent); rmErr != nil {
			return fmt.Errorf("cannot back up existing %s: %w (backup container cleanup failed for %s: %v)", label, err, backupParent, rmErr)
		}
		return fmt.Errorf("cannot back up existing %s: %w", label, err)
	}

	if err := ops.rename(preparedDir, destDir); err != nil {
		if restoreErr := ops.rename(backupDir, destDir); restoreErr != nil {
			return fmt.Errorf("cannot move %s into place: %w (rollback failed; original installation preserved at %s: %v)", label, err, backupDir, restoreErr)
		}
		if rmErr := ops.removeAll(backupParent); rmErr != nil {
			return fmt.Errorf("cannot move %s into place: %w (original installation restored, but backup container cleanup failed for %s: %v)", label, err, backupParent, rmErr)
		}
		return fmt.Errorf("cannot move %s into place: %w", label, err)
	}

	if err := ops.removeAll(backupParent); err != nil {
		ops.warn("%s installed, but failed to remove backup directory %s: %v", label, backupParent, err)
	}
	return nil
}

func downloadFilename(rawURL string) string {
	name := filepath.Base(rawURL)
	if name == "" || name == "." || name == ".." || name == string(filepath.Separator) {
		return "archive.zip"
	}
	return name
}

func validateExecutable(path, name string) error {
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("validation failed: expected executable %s not found: %w", name, err)
	}
	if info.IsDir() {
		return fmt.Errorf("validation failed: expected executable %s is a directory", name)
	}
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
