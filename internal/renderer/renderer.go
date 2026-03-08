// Package renderer expands {{variable}} placeholders in a prompt template.
package renderer

import (
	"fmt"
	"regexp"
	"strings"
)

// varPattern matches {{variableName}} tokens (letters, digits, underscores).
var varPattern = regexp.MustCompile(`\{\{([a-zA-Z_][a-zA-Z0-9_]*)\}\}`)

// Render replaces all {{key}} occurrences in tmpl with the corresponding value
// from vars. Returns an error listing any variables that are present in the
// template but missing from vars.
func Render(tmpl string, vars map[string]string) (string, error) {
	// 変数不足エラー: テンプレート内の全変数を先にチェック
	missing := collectMissing(tmpl, vars)
	if len(missing) > 0 {
		return "", fmt.Errorf("missing template variables: %s", strings.Join(missing, ", "))
	}

	result := varPattern.ReplaceAllStringFunc(tmpl, func(match string) string {
		key := match[2 : len(match)-2] // strip {{ and }}
		return vars[key]
	})
	return result, nil
}

// collectMissing returns variable names referenced in tmpl but absent from vars.
func collectMissing(tmpl string, vars map[string]string) []string {
	seen := map[string]bool{}
	var missing []string
	for _, m := range varPattern.FindAllStringSubmatch(tmpl, -1) {
		key := m[1]
		if _, ok := vars[key]; !ok && !seen[key] {
			missing = append(missing, key)
			seen[key] = true
		}
	}
	return missing
}
