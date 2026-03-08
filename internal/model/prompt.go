// Package model defines the core data types used across the prompt manager.
package model

import "time"

// Prompt represents a loaded prompt template with its source filename.
type Prompt struct {
	Name    string // filename without extension (e.g. "coder")
	Content string // raw Markdown content
}

// LogEntry is a single JSONL record written to logs/prompts.jsonl.
type LogEntry struct {
	Time   time.Time         `json:"time"`
	Prompt string            `json:"prompt"`
	Vars   map[string]string `json:"vars"`
}
