package cmd

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolveLogFile(t *testing.T) {
	tempDir := t.TempDir()

	webLog := filepath.Join(tempDir, "web.log")
	if err := os.WriteFile(webLog, []byte("web log content\n"), 0644); err != nil {
		t.Fatalf("failed to create dummy web.log: %v", err)
	}

	found := resolveLogFile(tempDir, "web")
	if found != webLog {
		t.Errorf("expected %s, got %s", webLog, found)
	}

	missing := resolveLogFile(tempDir, "nonexistent")
	if missing != "" {
		t.Errorf("expected empty string for nonexistent log file, got %s", missing)
	}
}

func TestTailFile(t *testing.T) {
	tempDir := t.TempDir()
	logPath := filepath.Join(tempDir, "test.log")
	content := "line 1\nline 2\nline 3\nline 4\nline 5\n"

	if err := os.WriteFile(logPath, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write test log: %v", err)
	}

	if err := tailFile(logPath, 3); err != nil {
		t.Fatalf("tailFile failed: %v", err)
	}
}
