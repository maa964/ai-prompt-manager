package renderer_test

import (
	"testing"

	"github.com/maaa/ai-prompt-manager/internal/renderer"
)

func TestRender_basic(t *testing.T) {
	tmpl := "Task:\n{{task}}"
	vars := map[string]string{"task": "fix build"}

	got, err := renderer.Render(tmpl, vars)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := "Task:\nfix build"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestRender_multipleVars(t *testing.T) {
	tmpl := "Lang: {{lang}}\nCode: {{code}}"
	vars := map[string]string{"lang": "Go", "code": "fmt.Println()"}

	got, err := renderer.Render(tmpl, vars)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := "Lang: Go\nCode: fmt.Println()"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestRender_missingVar(t *testing.T) {
	tmpl := "Hello {{name}}"
	vars := map[string]string{}

	_, err := renderer.Render(tmpl, vars)
	if err == nil {
		t.Fatal("expected error for missing variable, got nil")
	}
}

func TestRender_noVars(t *testing.T) {
	tmpl := "No variables here."
	got, err := renderer.Render(tmpl, map[string]string{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != tmpl {
		t.Errorf("got %q, want %q", got, tmpl)
	}
}
