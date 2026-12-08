package tools

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestClaudeReadTool verifies the Read tool returns real line-numbered content
// (not the auto-generated stub's "not fully wired yet") and that it resolves to
// the working implementation even though generated_tools.go also registers a
// 'Read' stub later in the registry.
func TestClaudeReadTool(t *testing.T) {
	r := NewRegistry()

	tool, ok := r.Find("Read")
	if !ok {
		t.Fatal("Read tool not found in registry")
	}
	if len(tool.Parameters) == 0 {
		t.Fatal("Read tool has empty Parameters schema")
	}

	dir := t.TempDir()
	p := filepath.Join(dir, "sample.txt")
	content := "line one\nline two\nline three"
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatalf("setup write: %v", err)
	}

	t.Run("resolves to the real implementation, not the stub", func(t *testing.T) {
		res, err := tool.Execute(map[string]interface{}{
			"file_path": p,
		})
		if err != nil {
			t.Fatalf("Execute failed: %v", err)
		}
		if strings.Contains(res, "not fully wired yet") {
			t.Fatalf("resolved to the auto-generated stub: %q", res)
		}
	})

	t.Run("returns cat -n style line numbers", func(t *testing.T) {
		res, err := tool.Execute(map[string]interface{}{
			"file_path": p,
		})
		if err != nil {
			t.Fatalf("Execute failed: %v", err)
		}
		for _, want := range []string{"1\tline one", "2\tline two", "3\tline three"} {
			if !strings.Contains(res, want) {
				t.Errorf("expected %q in output, got:\n%s", want, res)
			}
		}
	})

	t.Run("offset and limit page correctly", func(t *testing.T) {
		res, err := tool.Execute(map[string]interface{}{
			"file_path": p,
			"offset":    2,
			"limit":     1,
		})
		if err != nil {
			t.Fatalf("Execute failed: %v", err)
		}
		if !strings.Contains(res, "line two") {
			t.Errorf("expected line two, got:\n%s", res)
		}
		if strings.Contains(res, "line one") || strings.Contains(res, "line three") {
			t.Errorf("offset/limit leaked out-of-range lines:\n%s", res)
		}
	})

	t.Run("offset past end reports line count", func(t *testing.T) {
		res, err := tool.Execute(map[string]interface{}{
			"file_path": p,
			"offset":    999,
		})
		if err != nil {
			t.Fatalf("Execute failed: %v", err)
		}
		if !strings.Contains(res, "3 lines") {
			t.Errorf("expected line-count message, got:\n%s", res)
		}
	})

	t.Run("missing file_path errors", func(t *testing.T) {
		if _, err := tool.Execute(map[string]interface{}{}); err == nil {
			t.Error("expected error for missing file_path, got nil")
		}
	})

	t.Run("nonexistent file errors", func(t *testing.T) {
		if _, err := tool.Execute(map[string]interface{}{
			"file_path": filepath.Join(dir, "nope.txt"),
		}); err == nil {
			t.Error("expected error for nonexistent file, got nil")
		}
	})
}
