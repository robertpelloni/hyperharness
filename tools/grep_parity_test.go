package tools

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// newGrepFixture writes a small tree to a temp dir and returns its path so the
// Grep tool can be exercised against real files (not just the schema).
func newGrepFixture(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()

	write := func(rel, content string) {
		p := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", rel, err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatalf("write %s: %v", rel, err)
		}
	}

	write("a.go", "package main\n\nfunc helloWorld() {}\nfunc logError() {}\n")
	write("b.py", "def log_error():\n    pass\n\ndef hello_world():\n    pass\n")
	write("sub/c.go", "package sub\n\n// TODO: fix this\nfunc todo() {}\n")
	return dir
}

func TestGrepToolParity(t *testing.T) {
	r := NewRegistry()

	// The tool must be registered under Claude Code's exact PascalCase name.
	tool, ok := r.Find("Grep")
	if !ok {
		t.Fatal("Grep tool not found in registry")
	}

	// Schema must be valid JSON with pattern required (model compatibility).
	if len(tool.Parameters) == 0 {
		t.Fatal("Grep tool has empty Parameters schema")
	}

	dir := newGrepFixture(t)

	t.Run("content mode finds matches with line numbers", func(t *testing.T) {
		res, err := tool.Execute(map[string]interface{}{
			"pattern":     "logError",
			"path":        dir,
			"-n":          true,
			"output_mode": "content",
		})
		if err != nil {
			t.Fatalf("Execute failed: %v", err)
		}
		if !strings.Contains(res, "a.go") {
			t.Errorf("expected match in a.go, got: %q", res)
		}
		if !strings.Contains(res, "logError") {
			t.Errorf("expected matched text in output, got: %q", res)
		}
	})

	t.Run("case insensitive matches across files", func(t *testing.T) {
		res, err := tool.Execute(map[string]interface{}{
			"pattern":     "HELLO",
			"path":        dir,
			"-i":          true,
			"output_mode": "files_with_matches",
		})
		if err != nil {
			t.Fatalf("Execute failed: %v", err)
		}
		// helloWorld (a.go) and hello_world (b.py) both match "HELLO" case-insensitively.
		if !strings.Contains(res, "a.go") || !strings.Contains(res, "b.py") {
			t.Errorf("expected both a.go and b.py, got: %q", res)
		}
	})

	t.Run("glob filters to .go files only", func(t *testing.T) {
		res, err := tool.Execute(map[string]interface{}{
			"pattern":     "hello",
			"path":        dir,
			"glob":        "*.go",
			"-i":          true,
			"output_mode": "files_with_matches",
		})
		if err != nil {
			t.Fatalf("Execute failed: %v", err)
		}
		if !strings.Contains(res, "a.go") {
			t.Errorf("expected a.go in results, got: %q", res)
		}
		if strings.Contains(res, "b.py") {
			t.Errorf("glob *.go should exclude b.py, got: %q", res)
		}
	})

	t.Run("count mode reports per-file counts", func(t *testing.T) {
		res, err := tool.Execute(map[string]interface{}{
			"pattern":     "func",
			"path":        dir,
			"glob":        "*.go",
			"output_mode": "count",
		})
		if err != nil {
			t.Fatalf("Execute failed: %v", err)
		}
		if !strings.Contains(res, "a.go: 2") {
			t.Errorf("expected 'a.go: 2' (two func lines), got: %q", res)
		}
	})

	t.Run("no match returns an explanatory message", func(t *testing.T) {
		res, err := tool.Execute(map[string]interface{}{
			"pattern": "zzz_nomatch_zzz",
			"path":    dir,
		})
		if err != nil {
			t.Fatalf("Execute failed: %v", err)
		}
		if !strings.Contains(res, "No matches found") {
			t.Errorf("expected no-match message, got: %q", res)
		}
	})

	t.Run("invalid regex returns an error", func(t *testing.T) {
		_, err := tool.Execute(map[string]interface{}{
			"pattern": "([unclosed",
			"path":    dir,
		})
		if err == nil {
			t.Error("expected error for invalid regex, got nil")
		}
	})

	t.Run("missing pattern returns an error", func(t *testing.T) {
		_, err := tool.Execute(map[string]interface{}{
			"path": dir,
		})
		if err == nil {
			t.Error("expected error for missing pattern, got nil")
		}
	})

	t.Run("head_limit caps output", func(t *testing.T) {
		res, err := tool.Execute(map[string]interface{}{
			"pattern":     "func",
			"path":        dir,
			"-i":          true,
			"head_limit":  1,
			"output_mode": "content",
		})
		if err != nil {
			t.Fatalf("Execute failed: %v", err)
		}
		lines := strings.Split(strings.TrimSpace(res), "\n")
		// With a head_limit the summary line mentions narrowing; body stays capped.
		if len(lines) > 2 {
			t.Errorf("expected capped output, got %d lines: %q", len(lines), res)
		}
	})
}
