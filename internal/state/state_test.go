package state

import (
	"path/filepath"
	"testing"
)

func TestLoadMissingReturnsEmptyState(t *testing.T) {
	root := t.TempDir()
	s, err := Load(root)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}
	if s.ProjectRoot != root {
		t.Fatalf("ProjectRoot = %q, want %q", s.ProjectRoot, root)
	}
	if s.ProjectHash == "" {
		t.Fatal("ProjectHash is empty")
	}
}

func TestSaveAndLoad(t *testing.T) {
	root := t.TempDir()
	s := New(root)
	s.MarkActivePHP("8.3.31")
	if err := s.Save(); err != nil {
		t.Fatalf("Save returned error: %v", err)
	}

	loaded, err := Load(root)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}
	if loaded.ActivePHP != "8.3.31" {
		t.Fatalf("ActivePHP = %q, want 8.3.31", loaded.ActivePHP)
	}
}

func TestHashProjectStable(t *testing.T) {
	path := filepath.Join("C:", "work", "demo")
	a := HashProject(path)
	b := HashProject(path)
	if a != b {
		t.Fatalf("hashes differ: %q vs %q", a, b)
	}
}
