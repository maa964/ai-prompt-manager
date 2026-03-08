// Package logger appends rendered prompt records to a JSONL log file.
package logger

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/maaa/ai-prompt-manager/internal/model"
)

// Append writes one LogEntry (as a single JSON line) to logPath.
// The logs directory is created automatically if it does not exist.
func Append(logPath, rendered string, vars map[string]string) error {
	// ログディレクトリを自動作成
	if err := os.MkdirAll(filepath.Dir(logPath), 0o755); err != nil {
		return fmt.Errorf("create log dir: %w", err)
	}

	entry := model.LogEntry{
		Time:   time.Now().UTC(),
		Prompt: rendered,
		Vars:   vars,
	}

	data, err := json.Marshal(entry)
	if err != nil {
		// JSON シリアライズエラー
		return fmt.Errorf("marshal log entry: %w", err)
	}

	// ログファイルに追記 (O_APPEND)
	f, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return fmt.Errorf("open log file %q: %w", logPath, err)
	}
	defer f.Close()

	// 1行 = 1 JSON オブジェクト (JSONL)
	if _, err := fmt.Fprintln(f, string(data)); err != nil {
		return fmt.Errorf("write log entry: %w", err)
	}
	return nil
}
