package supervisor

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/vikrezdev/phpvm/internal/manifest"
	"github.com/vikrezdev/phpvm/internal/resolver"
	"github.com/vikrezdev/phpvm/internal/state"
)

func TestWebServerDisabledWhenServerNone(t *testing.T) {
	m := &manifest.Manifest{Server: &manifest.ServerSection{Engine: "none"}}
	s := New(m, &resolver.ResolvedRuntime{}, state.New(t.TempDir()))
	if s.webServerEnabled() {
		t.Fatal("web server should be disabled")
	}
}

func TestWriteMySQLConfig(t *testing.T) {
	root := t.TempDir()
	m := &manifest.Manifest{ProjectRoot: root}
	s := New(m, &resolver.ResolvedRuntime{}, state.New(root))
	dataDir := filepath.Join(root, ".phpvm", "mysql", "data")
	path, err := s.writeMySQLConfig("8.4.10", dataDir, 3307)
	if err != nil {
		t.Fatalf("writeMySQLConfig returned error: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	content := string(data)
	for _, want := range []string{"port=3307", "bind-address=127.0.0.1", "mysqlx=0"} {
		if !strings.Contains(content, want) {
			t.Fatalf("my.ini missing %q:\n%s", want, content)
		}
	}
}

func TestCleanupStalePIDsRemovesDeadProcess(t *testing.T) {
	root := t.TempDir()
	ps := state.New(root)
	ps.RunningPIDs["web"] = 999999
	ps.AllocatedPorts["web"] = 8080
	s := New(&manifest.Manifest{ProjectRoot: root}, &resolver.ResolvedRuntime{}, ps)

	cleaned := s.CleanupStalePIDs()
	if len(cleaned) != 1 {
		t.Fatalf("cleaned count = %d, want 1", len(cleaned))
	}
	if _, ok := ps.RunningPIDs["web"]; ok {
		t.Fatal("stale PID was not removed")
	}
}

func TestDocumentRootDefaultsToPublic(t *testing.T) {
	root := t.TempDir()
	m := &manifest.Manifest{ProjectRoot: root}
	s := New(m, &resolver.ResolvedRuntime{}, state.New(root))
	if got := s.documentRoot(); got == root {
		t.Fatalf("documentRoot = %q, want public child", got)
	}
}
