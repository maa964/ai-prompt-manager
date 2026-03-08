// Package loader is responsible for reading Markdown prompt files from disk.
package loader

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/maaa/ai-prompt-manager/internal/model"
)

// Load reads a single prompt file by name (without extension) from the given directory.
// Returns an error if the file does not exist or cannot be read.
func Load(promptsDir, name string) (*model.Prompt, error) {
	filename := filepath.Join(promptsDir, name+".md")

	// ファイル存在チェック
	if _, err := os.Stat(filename); os.IsNotExist(err) {
		return nil, fmt.Errorf("prompt %q not found: %s", name, filename)
	}

	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("read prompt %q: %w", name, err)
	}

	return &model.Prompt{
		Name:    name,
		Content: strings.TrimSpace(string(data)),
	}, nil
}

// List returns the names of all available prompts (files ending in .md) in promptsDir.
func List(promptsDir string) ([]string, error) {
	entries, err := os.ReadDir(promptsDir)
	if err != nil {
		return nil, fmt.Errorf("list prompts dir %q: %w", promptsDir, err)
	}

	var names []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".md") {
			names = append(names, strings.TrimSuffix(e.Name(), ".md"))
		}
	}
	return names, nil
}
