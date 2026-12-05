package packs

import (
	"archive/zip"
	"bytes"
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/vikrezdev/phpvm/internal/paths"
	"github.com/vikrezdev/phpvm/registry"
)

func createTestZip(t *testing.T, files map[string]string) (string, string, string) {
	t.Helper()
	zipPath := filepath.Join(t.TempDir(), "test.zip")
	f, err := os.Create(zipPath)
	if err != nil {
		t.Fatalf("create zip: %v", err)
	}

	zw := zip.NewWriter(f)
	for name, content := range files {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatalf("create zip entry %s: %v", name, err)
		}
		if _, err := w.Write([]byte(content)); err != nil {
			t.Fatalf("write zip entry %s: %v", name, err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("close zip writer: %v", err)
	}
	if err := f.Close(); err != nil {
		t.Fatalf("close zip file: %v", err)
	}

	data, err := os.ReadFile(zipPath)
	if err != nil {
		t.Fatalf("read zip: %v", err)
	}
	shaSum := sha256.Sum256(data)
	md5Sum := md5.Sum(data)
	return zipPath, hex.EncodeToString(shaSum[:]), hex.EncodeToString(md5Sum[:])
}

func localDownloadOp(srcPath string) func(url, destDir, filename string) (string, error) {
	return func(url, destDir, filename string) (string, error) {
		data, err := os.ReadFile(srcPath)
		if err != nil {
			return "", err
		}
		dst := filepath.Join(destDir, filename)
		if err := os.WriteFile(dst, data, 0644); err != nil {
			return "", err
		}
		return dst, nil
	}
}

func seedExistingInstallation(t *testing.T, destDir, relFile, content string) {
	t.Helper()
	fullPath := filepath.Join(destDir, relFile)
	if err := os.MkdirAll(filepath.Dir(fullPath), 0755); err != nil {
		t.Fatalf("mkdir seed: %v", err)
	}
	if err := os.WriteFile(fullPath, []byte(content), 0644); err != nil {
		t.Fatalf("write seed: %v", err)
	}
}

func assertFileContent(t *testing.T, path, expected string) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("expected file %s to exist: %v", path, err)
	}
	if string(data) != expected {
		t.Fatalf("file %s content = %q, want %q", path, string(data), expected)
	}
}

func assertNoTempDirsLeft(t *testing.T, parentDir string) {
	t.Helper()
	entries, err := os.ReadDir(parentDir)
	if err != nil {
		if os.IsNotExist(err) {
			return
		}
		t.Fatalf("read parent dir %s: %v", parentDir, err)
	}
	for _, entry := range entries {
		name := entry.Name()
		if strings.HasPrefix(name, ".download-") || strings.HasPrefix(name, ".staging-") || strings.HasPrefix(name, ".backup-") {
			t.Fatalf("leftover temporary directory found in %s: %s", parentDir, name)
		}
	}
}

func TestInstall_NewInstallations(t *testing.T) {
	t.Setenv("APPDATA", t.TempDir())

	t.Run("PHP", func(t *testing.T) {
		zipPath, sha, _ := createTestZip(t, map[string]string{
			"php.exe":             "php-new-binary",
			"php8.dll":            "php-dll",
			"php.ini-development": "; dev ini",
			"ext/php_curl.dll":    "curl",
		})
		ops := defaultInstallOps()
		ops.download = localDownloadOp(zipPath)

		info := &registry.BuildInfo{URL: "https://example.test/php-8.4.22.zip", SHA256: sha}
		if err := installPHPWithOps("8.4.22", info, false, ops); err != nil {
			t.Fatalf("installPHPWithOps failed: %v", err)
		}

		assertFileContent(t, paths.PHPExe("8.4.22"), "php-new-binary")
		assertFileContent(t, filepath.Join(paths.PHPDir("8.4.22"), "php.ini"), "; dev ini")
		assertNoTempDirsLeft(t, filepath.Dir(paths.PHPDir("8.4.22")))
	})

	t.Run("Nginx", func(t *testing.T) {
		zipPath, sha, _ := createTestZip(t, map[string]string{
			"nginx-1.30.3/nginx.exe":       "nginx-new-binary",
			"nginx-1.30.3/conf/nginx.conf": "worker_processes 1;",
		})
		ops := defaultInstallOps()
		ops.download = localDownloadOp(zipPath)

		info := &registry.BuildInfo{URL: "https://example.test/nginx-1.30.3.zip", SHA256: sha}
		if err := installNginxWithOps("1.30.3", info, false, ops); err != nil {
			t.Fatalf("installNginxWithOps failed: %v", err)
		}

		assertFileContent(t, paths.NginxExe("1.30.3"), "nginx-new-binary")
		assertNoTempDirsLeft(t, filepath.Dir(paths.ServiceDir("nginx", "1.30.3")))
	})

	t.Run("MySQL", func(t *testing.T) {
		zipPath, _, md5Hex := createTestZip(t, map[string]string{
			"mysql-8.4.10-winx64/bin/mysqld.exe": "mysqld-new-binary",
		})
		ops := defaultInstallOps()
		ops.download = localDownloadOp(zipPath)

		info := &registry.BuildInfo{URL: "https://example.test/mysql-8.4.10-winx64.zip", MD5: md5Hex}
		if err := installMySQLWithOps("8.4.10", info, false, ops); err != nil {
			t.Fatalf("installMySQLWithOps failed: %v", err)
		}

		assertFileContent(t, paths.MySQLdExe("8.4.10"), "mysqld-new-binary")
		assertNoTempDirsLeft(t, filepath.Dir(paths.ServiceDir("mysql", "8.4.10")))
	})
}

func TestInstall_FailedDownloadPreservesExisting(t *testing.T) {
	t.Setenv("APPDATA", t.TempDir())

	destDir := paths.PHPDir("8.4.22")
	seedExistingInstallation(t, destDir, filepath.Join("bin", "php.exe"), "php-existing-binary")

	ops := defaultInstallOps()
	ops.download = func(url, destDir, filename string) (string, error) {
		// Simulate partial file written before failure.
		_ = os.WriteFile(filepath.Join(destDir, filename), []byte("partial"), 0644)
		return "", errors.New("simulated network failure")
	}

	info := &registry.BuildInfo{URL: "https://example.test/php-8.4.22.zip", SHA256: "abc"}
	err := installPHPWithOps("8.4.22", info, true, ops)
	if err == nil || !strings.Contains(err.Error(), "simulated network failure") {
		t.Fatalf("expected download error, got: %v", err)
	}

	assertFileContent(t, paths.PHPExe("8.4.22"), "php-existing-binary")
	assertNoTempDirsLeft(t, filepath.Dir(destDir))
}

func TestInstall_FailedChecksumPreservesExisting(t *testing.T) {
	t.Setenv("APPDATA", t.TempDir())

	destDir := paths.ServiceDir("nginx", "1.30.3")
	seedExistingInstallation(t, destDir, "nginx.exe", "nginx-existing-binary")

	zipPath, _, _ := createTestZip(t, map[string]string{
		"nginx-1.30.3/nginx.exe": "nginx-replacement-binary",
	})
	ops := defaultInstallOps()
	ops.download = localDownloadOp(zipPath)

	info := &registry.BuildInfo{
		URL:    "https://example.test/nginx-1.30.3.zip",
		SHA256: strings.Repeat("0", 64),
	}
	err := installNginxWithOps("1.30.3", info, true, ops)
	if err == nil || !strings.Contains(err.Error(), "checksum mismatch") {
		t.Fatalf("expected checksum mismatch error, got: %v", err)
	}

	assertFileContent(t, paths.NginxExe("1.30.3"), "nginx-existing-binary")
	assertNoTempDirsLeft(t, filepath.Dir(destDir))
}

func TestInstall_FailedExtractionPreservesExisting(t *testing.T) {
	t.Setenv("APPDATA", t.TempDir())

	destDir := paths.ServiceDir("mysql", "8.4.10")
	seedExistingInstallation(t, destDir, filepath.Join("bin", "mysqld.exe"), "mysqld-existing-binary")

	corruptZip := filepath.Join(t.TempDir(), "corrupt.zip")
	payload := []byte("this is not a valid zip archive")
	if err := os.WriteFile(corruptZip, payload, 0644); err != nil {
		t.Fatalf("write corrupt zip: %v", err)
	}
	sum := sha256.Sum256(payload)

	ops := defaultInstallOps()
	ops.download = localDownloadOp(corruptZip)

	info := &registry.BuildInfo{
		URL:    "https://example.test/mysql-8.4.10-winx64.zip",
		SHA256: hex.EncodeToString(sum[:]),
	}
	err := installMySQLWithOps("8.4.10", info, true, ops)
	if err == nil || !strings.Contains(err.Error(), "extraction failed") {
		t.Fatalf("expected extraction error, got: %v", err)
	}

	assertFileContent(t, paths.MySQLdExe("8.4.10"), "mysqld-existing-binary")
	assertNoTempDirsLeft(t, filepath.Dir(destDir))
}

func TestInstall_FailedValidationPreservesExisting(t *testing.T) {
	t.Setenv("APPDATA", t.TempDir())

	destDir := paths.PHPDir("8.4.22")
	seedExistingInstallation(t, destDir, filepath.Join("bin", "php.exe"), "php-existing-binary")

	// Valid ZIP with matching checksum, but missing php.exe.
	zipPath, sha, _ := createTestZip(t, map[string]string{
		"README.txt": "no executable here",
	})
	ops := defaultInstallOps()
	ops.download = localDownloadOp(zipPath)

	info := &registry.BuildInfo{URL: "https://example.test/php-8.4.22.zip", SHA256: sha}
	err := installPHPWithOps("8.4.22", info, true, ops)
	if err == nil || !strings.Contains(err.Error(), "validation failed") {
		t.Fatalf("expected validation error, got: %v", err)
	}

	assertFileContent(t, paths.PHPExe("8.4.22"), "php-existing-binary")
	assertNoTempDirsLeft(t, filepath.Dir(destDir))
}

func TestInstall_ForceReinstallReplacesExisting(t *testing.T) {
	t.Setenv("APPDATA", t.TempDir())

	t.Run("PHP", func(t *testing.T) {
		destDir := paths.PHPDir("8.4.22")
		seedExistingInstallation(t, destDir, filepath.Join("bin", "php.exe"), "php-old-binary")

		zipPath, sha, _ := createTestZip(t, map[string]string{
			"php.exe":             "php-new-binary",
			"php.ini-development": "; new ini",
		})
		ops := defaultInstallOps()
		ops.download = localDownloadOp(zipPath)

		info := &registry.BuildInfo{URL: "https://example.test/php-8.4.22.zip", SHA256: sha}
		if err := installPHPWithOps("8.4.22", info, true, ops); err != nil {
			t.Fatalf("forced PHP reinstall failed: %v", err)
		}

		assertFileContent(t, paths.PHPExe("8.4.22"), "php-new-binary")
		assertNoTempDirsLeft(t, filepath.Dir(destDir))
	})

	t.Run("Nginx", func(t *testing.T) {
		destDir := paths.ServiceDir("nginx", "1.30.3")
		seedExistingInstallation(t, destDir, "nginx.exe", "nginx-old-binary")

		zipPath, sha, _ := createTestZip(t, map[string]string{
			"nginx-1.30.3/nginx.exe": "nginx-new-binary",
		})
		ops := defaultInstallOps()
		ops.download = localDownloadOp(zipPath)

		info := &registry.BuildInfo{URL: "https://example.test/nginx-1.30.3.zip", SHA256: sha}
		if err := installNginxWithOps("1.30.3", info, true, ops); err != nil {
			t.Fatalf("forced Nginx reinstall failed: %v", err)
		}

		assertFileContent(t, paths.NginxExe("1.30.3"), "nginx-new-binary")
		assertNoTempDirsLeft(t, filepath.Dir(destDir))
	})

	t.Run("MySQL", func(t *testing.T) {
		destDir := paths.ServiceDir("mysql", "8.4.10")
		seedExistingInstallation(t, destDir, filepath.Join("bin", "mysqld.exe"), "mysqld-old-binary")

		zipPath, sha, _ := createTestZip(t, map[string]string{
			"mysql-8.4.10-winx64/bin/mysqld.exe": "mysqld-new-binary",
		})
		ops := defaultInstallOps()
		ops.download = localDownloadOp(zipPath)

		info := &registry.BuildInfo{URL: "https://example.test/mysql-8.4.10-winx64.zip", SHA256: sha}
		if err := installMySQLWithOps("8.4.10", info, true, ops); err != nil {
			t.Fatalf("forced MySQL reinstall failed: %v", err)
		}

		assertFileContent(t, paths.MySQLdExe("8.4.10"), "mysqld-new-binary")
		assertNoTempDirsLeft(t, filepath.Dir(destDir))
	})
}

func TestInstall_FailedReplacementRestoresBackup(t *testing.T) {
	t.Setenv("APPDATA", t.TempDir())

	destDir := paths.PHPDir("8.4.22")
	seedExistingInstallation(t, destDir, filepath.Join("bin", "php.exe"), "php-original-binary")

	zipPath, sha, _ := createTestZip(t, map[string]string{
		"php.exe":             "php-new-binary",
		"php.ini-development": "; new ini",
	})

	renameCalls := 0
	ops := defaultInstallOps()
	ops.download = localDownloadOp(zipPath)
	ops.rename = func(oldpath, newpath string) error {
		renameCalls++
		// Call 1: destDir -> backupDir (succeeds)
		// Call 2: stagingDir -> destDir (simulated failure)
		// Call 3: backupDir -> destDir (rollback succeeds)
		if renameCalls == 2 {
			return errors.New("simulated replacement rename failure")
		}
		return os.Rename(oldpath, newpath)
	}

	info := &registry.BuildInfo{URL: "https://example.test/php-8.4.22.zip", SHA256: sha}
	err := installPHPWithOps("8.4.22", info, true, ops)
	if err == nil || !strings.Contains(err.Error(), "simulated replacement rename failure") {
		t.Fatalf("expected replacement failure, got: %v", err)
	}
	if renameCalls != 3 {
		t.Fatalf("expected 3 rename calls (backup, failed swap, rollback), got %d", renameCalls)
	}

	assertFileContent(t, paths.PHPExe("8.4.22"), "php-original-binary")
	assertNoTempDirsLeft(t, filepath.Dir(destDir))
}

func TestInstall_StagingCreatedOnSameFilesystemAsDestination(t *testing.T) {
	t.Setenv("APPDATA", t.TempDir())

	destDir := paths.PHPDir("8.4.22")
	expectedParent := filepath.Dir(destDir)

	zipPath, sha, _ := createTestZip(t, map[string]string{
		"php.exe":             "php-new-binary",
		"php.ini-development": "; dev ini",
	})

	var capturedDownloadDir string
	var capturedStagingDir string

	ops := defaultInstallOps()
	ops.download = func(url, dlDir, filename string) (string, error) {
		capturedDownloadDir = dlDir
		return localDownloadOp(zipPath)(url, dlDir, filename)
	}
	ops.extractZip = func(zp, stagingDir string) error {
		capturedStagingDir = stagingDir
		return extractZip(zp, stagingDir)
	}

	info := &registry.BuildInfo{URL: "https://example.test/php-8.4.22.zip", SHA256: sha}
	if err := installPHPWithOps("8.4.22", info, false, ops); err != nil {
		t.Fatalf("installPHPWithOps failed: %v", err)
	}

	if filepath.Dir(capturedStagingDir) != expectedParent {
		t.Fatalf("staging dir parent = %q, want %q", filepath.Dir(capturedStagingDir), expectedParent)
	}
	if filepath.VolumeName(capturedStagingDir) != filepath.VolumeName(destDir) {
		t.Fatalf("staging dir volume = %q, want %q", filepath.VolumeName(capturedStagingDir), filepath.VolumeName(destDir))
	}
	if filepath.Dir(capturedDownloadDir) != expectedParent {
		t.Fatalf("download dir parent = %q, want %q", filepath.Dir(capturedDownloadDir), expectedParent)
	}
	assertNoTempDirsLeft(t, expectedParent)
}

func TestInstall_PostSuccessDownloadCleanupFailureWarnsWithoutFailing(t *testing.T) {
	t.Setenv("APPDATA", t.TempDir())

	zipPath, sha, _ := createTestZip(t, map[string]string{
		"php.exe":             "php-new-binary",
		"php.ini-development": "; dev ini",
	})

	var warnBuf bytes.Buffer
	var failedPath string
	cleanupErr := errors.New("simulated download dir busy")

	ops := defaultInstallOps()
	ops.download = localDownloadOp(zipPath)
	ops.warnWriter = &warnBuf
	ops.removeAll = func(path string) error {
		if strings.HasPrefix(filepath.Base(path), ".download-") {
			failedPath = path
			return cleanupErr
		}
		return os.RemoveAll(path)
	}

	info := &registry.BuildInfo{URL: "https://example.test/php-8.4.22.zip", SHA256: sha}
	if err := installPHPWithOps("8.4.22", info, false, ops); err != nil {
		t.Fatalf("expected installation to succeed despite download cleanup failure, got: %v", err)
	}

	assertFileContent(t, paths.PHPExe("8.4.22"), "php-new-binary")
	if failedPath == "" {
		t.Fatal("expected download directory cleanup to be attempted")
	}
	warning := warnBuf.String()
	if !strings.Contains(warning, failedPath) || !strings.Contains(warning, cleanupErr.Error()) {
		t.Fatalf("expected warning to contain path %q and error %q, got: %q", failedPath, cleanupErr.Error(), warning)
	}
}

func TestInstall_PostSuccessStagingCleanupFailureWarnsWithoutFailing(t *testing.T) {
	t.Setenv("APPDATA", t.TempDir())

	zipPath, sha, _ := createTestZip(t, map[string]string{
		"nginx-1.30.3/nginx.exe": "nginx-new-binary",
	})

	var warnBuf bytes.Buffer
	var failedPath string
	cleanupErr := errors.New("simulated staging dir busy")

	ops := defaultInstallOps()
	ops.download = localDownloadOp(zipPath)
	ops.warnWriter = &warnBuf
	ops.removeAll = func(path string) error {
		if strings.HasPrefix(filepath.Base(path), ".staging-") {
			failedPath = path
			return cleanupErr
		}
		return os.RemoveAll(path)
	}

	info := &registry.BuildInfo{URL: "https://example.test/nginx-1.30.3.zip", SHA256: sha}
	if err := installNginxWithOps("1.30.3", info, false, ops); err != nil {
		t.Fatalf("expected installation to succeed despite staging cleanup failure, got: %v", err)
	}

	assertFileContent(t, paths.NginxExe("1.30.3"), "nginx-new-binary")
	if failedPath == "" {
		t.Fatal("expected staging directory cleanup to be attempted")
	}
	warning := warnBuf.String()
	if !strings.Contains(warning, failedPath) || !strings.Contains(warning, cleanupErr.Error()) {
		t.Fatalf("expected warning to contain path %q and error %q, got: %q", failedPath, cleanupErr.Error(), warning)
	}
}

func TestInstall_PostSuccessBackupCleanupFailureWarnsWithoutFailing(t *testing.T) {
	t.Setenv("APPDATA", t.TempDir())

	destDir := paths.ServiceDir("mysql", "8.4.10")
	seedExistingInstallation(t, destDir, filepath.Join("bin", "mysqld.exe"), "mysqld-old-binary")

	zipPath, sha, _ := createTestZip(t, map[string]string{
		"mysql-8.4.10-winx64/bin/mysqld.exe": "mysqld-new-binary",
	})

	var warnBuf bytes.Buffer
	var failedPath string
	cleanupErr := errors.New("simulated backup dir locked")

	ops := defaultInstallOps()
	ops.download = localDownloadOp(zipPath)
	ops.warnWriter = &warnBuf
	ops.removeAll = func(path string) error {
		if strings.HasPrefix(filepath.Base(path), ".backup-") {
			failedPath = path
			return cleanupErr
		}
		return os.RemoveAll(path)
	}

	info := &registry.BuildInfo{URL: "https://example.test/mysql-8.4.10-winx64.zip", SHA256: sha}
	if err := installMySQLWithOps("8.4.10", info, true, ops); err != nil {
		t.Fatalf("expected forced reinstall to succeed despite backup cleanup failure, got: %v", err)
	}

	assertFileContent(t, paths.MySQLdExe("8.4.10"), "mysqld-new-binary")
	if failedPath == "" {
		t.Fatal("expected backup directory cleanup to be attempted")
	}
	warning := warnBuf.String()
	if !strings.Contains(warning, failedPath) || !strings.Contains(warning, cleanupErr.Error()) {
		t.Fatalf("expected warning to contain path %q and error %q, got: %q", failedPath, cleanupErr.Error(), warning)
	}
}

func TestInstall_PreSuccessCleanupFailurePreservesPrimaryError(t *testing.T) {
	t.Setenv("APPDATA", t.TempDir())

	destDir := paths.PHPDir("8.4.22")
	seedExistingInstallation(t, destDir, filepath.Join("bin", "php.exe"), "php-existing-binary")

	primaryErr := errors.New("simulated primary download failure")
	cleanupErr := errors.New("simulated temp dir locked")
	var failedPath string

	ops := defaultInstallOps()
	ops.download = func(url, dlDir, filename string) (string, error) {
		return "", primaryErr
	}
	ops.removeAll = func(path string) error {
		if strings.HasPrefix(filepath.Base(path), ".download-") {
			failedPath = path
			return cleanupErr
		}
		return os.RemoveAll(path)
	}

	info := &registry.BuildInfo{URL: "https://example.test/php-8.4.22.zip", SHA256: "abc"}
	err := installPHPWithOps("8.4.22", info, true, ops)
	if err == nil {
		t.Fatal("expected installation to fail")
	}
	if !errors.Is(err, primaryErr) {
		t.Fatalf("expected returned error to wrap primary error %q, got: %v", primaryErr, err)
	}
	if !strings.Contains(err.Error(), cleanupErr.Error()) || !strings.Contains(err.Error(), failedPath) {
		t.Fatalf("expected returned error to include cleanup error %q and path %q, got: %v", cleanupErr, failedPath, err)
	}

	assertFileContent(t, paths.PHPExe("8.4.22"), "php-existing-binary")
}

func TestInstall_RollbackFailurePreservesBackupAndReportsPath(t *testing.T) {
	t.Setenv("APPDATA", t.TempDir())

	destDir := paths.PHPDir("8.4.22")
	seedExistingInstallation(t, destDir, filepath.Join("bin", "php.exe"), "php-original-binary")

	zipPath, sha, _ := createTestZip(t, map[string]string{
		"php.exe":             "php-new-binary",
		"php.ini-development": "; new ini",
	})

	var backupPath string
	renameCalls := 0
	ops := defaultInstallOps()
	ops.download = localDownloadOp(zipPath)
	ops.rename = func(oldpath, newpath string) error {
		renameCalls++
		switch renameCalls {
		case 1:
			// destDir -> backupDir succeeds
			backupPath = newpath
			return os.Rename(oldpath, newpath)
		case 2:
			// preparedDir -> destDir fails
			return errors.New("simulated swap failure")
		case 3:
			// backupDir -> destDir rollback also fails
			return errors.New("simulated rollback failure")
		default:
			return os.Rename(oldpath, newpath)
		}
	}

	info := &registry.BuildInfo{URL: "https://example.test/php-8.4.22.zip", SHA256: sha}
	err := installPHPWithOps("8.4.22", info, true, ops)
	if err == nil {
		t.Fatal("expected rollback failure error")
	}
	if !strings.Contains(err.Error(), "simulated swap failure") ||
		!strings.Contains(err.Error(), "simulated rollback failure") ||
		!strings.Contains(err.Error(), backupPath) {
		t.Fatalf("expected error to contain swap error, rollback error, and backup path %q, got: %v", backupPath, err)
	}

	// Original installation must remain intact in the preserved backup path.
	assertFileContent(t, filepath.Join(backupPath, "bin", "php.exe"), "php-original-binary")
}
