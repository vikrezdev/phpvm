package supervisor

import (
	"testing"

	"github.com/Vikrez22/phpvm/internal/manifest"
	"github.com/Vikrez22/phpvm/internal/resolver"
	"github.com/Vikrez22/phpvm/internal/state"
)

func TestWebServerDisabledWhenServerNone(t *testing.T) {
	m := &manifest.Manifest{Server: &manifest.ServerSection{Engine: "none"}}
	s := New(m, &resolver.ResolvedRuntime{}, state.New(t.TempDir()))
	if s.webServerEnabled() {
		t.Fatal("web server should be disabled")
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
