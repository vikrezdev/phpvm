package resolver

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestResolveExactVersion(t *testing.T) {
	withAppData(t, func(root string) {
		createPHPPack(t, root, "8.3.14")

		rt, err := ResolvePHP("8.3.14")
		if err != nil {
			t.Fatalf("ResolvePHP returned error: %v", err)
		}
		if rt.PHPVersion != "8.3.14" {
			t.Fatalf("PHPVersion = %q, want 8.3.14", rt.PHPVersion)
		}
		if !strings.HasSuffix(rt.PHPExe, filepath.Join("8.3.14", "bin", "php.exe")) {
			t.Fatalf("PHPExe = %q", rt.PHPExe)
		}
	})
}

func TestResolveMinorVersionToHighestPatch(t *testing.T) {
	withAppData(t, func(root string) {
		createPHPPack(t, root, "8.3.7")
		createPHPPack(t, root, "8.3.14")
		createPHPPack(t, root, "8.2.20")

		rt, err := ResolvePHP("8.3")
		if err != nil {
			t.Fatalf("ResolvePHP returned error: %v", err)
		}
		if rt.PHPVersion != "8.3.14" {
			t.Fatalf("PHPVersion = %q, want 8.3.14", rt.PHPVersion)
		}
	})
}

func TestResolveMissingVersion(t *testing.T) {
	withAppData(t, func(root string) {
		createPHPPack(t, root, "8.2.20")

		_, err := ResolvePHP("8.3")
		var notInstalled *ErrPackNotInstalled
		if !errors.As(err, &notInstalled) {
			t.Fatalf("error = %T %v, want ErrPackNotInstalled", err, err)
		}
	})
}

func TestMissingVersionErrorIncludesInstallHint(t *testing.T) {
	withAppData(t, func(root string) {
		_, err := ResolvePHP("8.3")
		if err == nil {
			t.Fatal("expected error, got nil")
		}
		if !strings.Contains(err.Error(), "phpvm install php@8.3") {
			t.Fatalf("error = %q, want install hint", err.Error())
		}
	})
}

func withAppData(t *testing.T, fn func(root string)) {
	t.Helper()
	appData := t.TempDir()
	oldAppData := os.Getenv("APPDATA")
	t.Setenv("APPDATA", appData)
	t.Cleanup(func() {
		if oldAppData == "" {
			os.Unsetenv("APPDATA")
		}
	})
	fn(filepath.Join(appData, "phpvm"))
}

func createPHPPack(t *testing.T, root, version string) {
	t.Helper()
	dirs := []string{
		filepath.Join(root, "runtimes", "php", version, "bin"),
		filepath.Join(root, "runtimes", "php", version, "ext"),
	}
	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}
}
