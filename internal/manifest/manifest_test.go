package manifest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseMinimalManifest(t *testing.T) {
	m, err := ParseFile(filepath.Join("..", "..", "testdata", "minimal-manifest.yml"))
	if err != nil {
		t.Fatalf("ParseFile returned error: %v", err)
	}
	if m.PhpvmSchema != "1" {
		t.Fatalf("schema = %q, want 1", m.PhpvmSchema)
	}
	if m.Runtime.PHP != "8.3" {
		t.Fatalf("runtime.php = %q, want 8.3", m.Runtime.PHP)
	}
}

func TestParseFullManifest(t *testing.T) {
	m, err := ParseFile(filepath.Join("..", "..", "testdata", "valid-manifest.yml"))
	if err != nil {
		t.Fatalf("ParseFile returned error: %v", err)
	}
	if m.Runtime.Node != "20" {
		t.Fatalf("runtime.node = %q, want 20", m.Runtime.Node)
	}
	if m.Database == nil || m.Database.Engine != "mysql" || m.Database.Version != "8" {
		t.Fatalf("database parsed incorrectly: %#v", m.Database)
	}
	if m.Server == nil || m.Server.Port != 8080 {
		t.Fatalf("server parsed incorrectly: %#v", m.Server)
	}
	if m.Environment["APP_ENV"] != "local" {
		t.Fatalf("environment parsed incorrectly: %#v", m.Environment)
	}
	if m.Project == nil || m.Project.Domain != "myapp.local" {
		t.Fatalf("project parsed incorrectly: %#v", m.Project)
	}
}

func TestMissingPhpvmField(t *testing.T) {
	path := writeManifest(t, `runtime:
  php: "8.3"
`)
	_, err := ParseFile(path)
	assertErrorContains(t, err, "missing required field 'phpvm'")
}

func TestMissingRuntimePHP(t *testing.T) {
	_, err := ParseFile(filepath.Join("..", "..", "testdata", "invalid-manifest.yml"))
	assertErrorContains(t, err, "missing required field 'runtime.php'")
}

func TestUnquotedVersion(t *testing.T) {
	path := writeManifest(t, `phpvm: "1"

runtime:
  php: 8.3
`)
	_, err := ParseFile(path)
	assertErrorContains(t, err, "runtime.php must be a quoted string")
}

func TestMissingDatabaseVersion(t *testing.T) {
	path := writeManifest(t, `phpvm: "1"

runtime:
  php: "8.3"

database:
  engine: mysql
`)
	_, err := ParseFile(path)
	assertErrorContains(t, err, "database.version is required")
}

func TestFindWalksUpDirectoryTree(t *testing.T) {
	root := t.TempDir()
	child := filepath.Join(root, "a", "b")
	if err := os.MkdirAll(child, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "runtime.yml"), []byte(`phpvm: "1"

runtime:
  php: "8.3"
`), 0644); err != nil {
		t.Fatal(err)
	}

	m, err := Find(child)
	if err != nil {
		t.Fatalf("Find returned error: %v", err)
	}
	if m.ProjectRoot != root {
		t.Fatalf("ProjectRoot = %q, want %q", m.ProjectRoot, root)
	}
}

func writeManifest(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "runtime.yml")
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	return path
}

func assertErrorContains(t *testing.T, err error, want string) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected error containing %q, got nil", want)
	}
	if !strings.Contains(err.Error(), want) {
		t.Fatalf("error = %q, want it to contain %q", err.Error(), want)
	}
}
