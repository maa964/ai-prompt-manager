// promptctl is the CLI entry point for the ai-prompt-manager.
//
// Usage:
//
//	promptctl render <name> [key=value ...]
//	promptctl list
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/maaa/ai-prompt-manager/internal/loader"
	"github.com/maaa/ai-prompt-manager/internal/logger"
	"github.com/maaa/ai-prompt-manager/internal/renderer"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

// run dispatches CLI sub-commands.
func run(args []string) error {
	if len(args) == 0 {
		printUsage()
		return nil
	}

	// 実行ファイルと同じ階層の2階層上がプロジェクトルート想定。
	// 環境変数 PROMPTS_DIR / LOG_PATH でオーバーライド可能。
	root := projectRoot()
	promptsDir := envOr("PROMPTS_DIR", filepath.Join(root, "prompts"))
	logPath := envOr("LOG_PATH", filepath.Join(root, "logs", "prompts.jsonl"))

	switch args[0] {
	case "render":
		return cmdRender(args[1:], promptsDir, logPath)
	case "list":
		return cmdList(promptsDir)
	default:
		return fmt.Errorf("unknown command %q. Available: render, list", args[0])
	}
}

// cmdRender handles: promptctl render <name> [key=value ...]
func cmdRender(args []string, promptsDir, logPath string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: promptctl render <name> [key=value ...]")
	}

	name := args[0]

	// key=value ペアをパース
	vars, err := parseVars(args[1:])
	if err != nil {
		return err
	}

	// プロンプトファイルをロード
	p, err := loader.Load(promptsDir, name)
	if err != nil {
		return err
	}

	// テンプレート変数を展開
	rendered, err := renderer.Render(p.Content, vars)
	if err != nil {
		return err
	}

	// 標準出力へ表示
	fmt.Println(rendered)

	// JSONL ログへ追記
	if err := logger.Append(logPath, rendered, vars); err != nil {
		// ログ書き込みエラーは警告扱い (処理は継続しない設計も可)
		return fmt.Errorf("log write: %w", err)
	}

	return nil
}

// cmdList handles: promptctl list
func cmdList(promptsDir string) error {
	names, err := loader.List(promptsDir)
	if err != nil {
		return err
	}
	if len(names) == 0 {
		fmt.Println("(no prompts found)")
		return nil
	}
	for _, n := range names {
		fmt.Println(n)
	}
	return nil
}

// parseVars converts ["key=value", ...] into a map[string]string.
// Returns an error for entries that do not contain "=".
func parseVars(pairs []string) (map[string]string, error) {
	vars := make(map[string]string, len(pairs))
	for _, p := range pairs {
		parts := strings.SplitN(p, "=", 2)
		if len(parts) != 2 {
			return nil, fmt.Errorf("invalid variable format %q (expected key=value)", p)
		}
		vars[parts[0]] = parts[1]
	}
	return vars, nil
}

// projectRoot resolves the repository root by walking up from the binary location.
// Falls back to the current working directory.
func projectRoot() string {
	// 開発時は cwd がリポジトリルート
	if cwd, err := os.Getwd(); err == nil {
		return cwd
	}
	return "."
}

// envOr returns the value of the environment variable key, or fallback if unset.
func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func printUsage() {
	fmt.Print(`promptctl - AI prompt management CLI

Commands:
  render <name> [key=value ...]   Render a prompt template and log the result
  list                            List available prompt templates

Environment variables:
  PROMPTS_DIR   Directory containing *.md prompt files (default: ./prompts)
  LOG_PATH      Path to JSONL log file (default: ./logs/prompts.jsonl)

Examples:
  promptctl render coder task="fix build error"
  promptctl render reviewer code="func main(){}" lang="Go"
  promptctl list
`)
}
