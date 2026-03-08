package loader_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/maaa/ai-prompt-manager/internal/loader"
)

func TestLoad_success(t *testing.T) {
	dir := t.TempDir()
	content := "Hello {{name}}"
	if err := os.WriteFile(filepath.Join(dir, "test.md"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	p, err := loader.Load(dir, "test")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p.Name != "test" {
		t.Errorf("name = %q, want %q", p.Name, "test")
	}
	if p.Content != content {
		t.Errorf("content = %q, want %q", p.Content, content)
	}
}

func TestLoad_notFound(t *testing.T) {
	dir := t.TempDir()
	_, err := loader.Load(dir, "nonexistent")
	if err == nil {
		t.Fatal("expected error for missing file, got nil")
	}
}

func TestList(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"a.md", "b.md", "readme.txt"} {
		os.WriteFile(filepath.Join(dir, name), []byte("x"), 0o644)
	}

	names, err := loader.List(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(names) != 2 {
		t.Errorf("got %d names, want 2: %v", len(names), names)
	}
}
