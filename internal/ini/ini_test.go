package ini

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/vikrezdev/phpvm/internal/manifest"
	"github.com/vikrezdev/phpvm/internal/resolver"
)

func TestGenerateWritesProjectIni(t *testing.T) {
	root := t.TempDir()
	rt := &resolver.ResolvedRuntime{
		PHPVersion: "8.3.31",
		PHPExtDir:  filepath.Join(root, "runtime", "ext"),
	}
	m := &manifest.Manifest{
		Extensions: []string{"redis", "intl"},
		Project:    &manifest.ProjectSection{Name: "demo"},
	}

	path, err := Generate(root, m, rt)
	if err != nil {
		t.Fatalf("Generate returned error: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	content := string(data)
	for _, want := range []string{"extension=curl", "extension=redis", "extension=intl", "Project: demo"} {
		if !strings.Contains(content, want) {
			t.Fatalf("php.ini missing %q:\n%s", want, content)
		}
	}
}
