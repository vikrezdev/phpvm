package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestUpdateManifestPHPVersionPreservesOtherContent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "runtime.yml")
	content := `phpvm: "1"

runtime:
  php: "8.3"
  node: "20"

extensions:
  - redis
`
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	if err := updateManifestPHPVersion(path, "8.4"); err != nil {
		t.Fatalf("updateManifestPHPVersion returned error: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	updated := string(data)
	if !strings.Contains(updated, `php: "8.4"`) {
		t.Fatalf("updated manifest missing new php version:\n%s", updated)
	}
	if !strings.Contains(updated, `node: "20"`) || !strings.Contains(updated, "- redis") {
		t.Fatalf("updated manifest did not preserve other fields:\n%s", updated)
	}
}
