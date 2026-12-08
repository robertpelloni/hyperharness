package tools

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestClaudeWriteTool verifies the Write tool creates and overwrites files with
// exact Claude Code semantics (file_path + content).
func TestClaudeWriteTool(t *testing.T) {
	r := NewRegistry()

	tool, ok := r.Find("Write")
	if !ok {
		t.Fatal("Write tool not found in registry")
	}
	if len(tool.Parameters) == 0 {
		t.Fatal("Write tool has empty Parameters schema")
	}

	dir := t.TempDir()

	t.Run("creates a new file", func(t *testing.T) {
		p := filepath.Join(dir, "new.txt")
		res, err := tool.Execute(map[string]interface{}{
			"file_path": p,
			"content":   "hello world",
		})
		if err != nil {
			t.Fatalf("Execute failed: %v", err)
		}
		if !strings.Contains(res, "Wrote") {
			t.Errorf("expected write confirmation, got: %q", res)
		}
		data, err := os.ReadFile(p)
		if err != nil {
			t.Fatalf("file not created: %v", err)
		}
		if string(data) != "hello world" {
			t.Errorf("content mismatch: %q", data)
		}
	})

	t.Run("creates parent directories", func(t *testing.T) {
		p := filepath.Join(dir, "nested", "deep", "file.txt")
		_, err := tool.Execute(map[string]interface{}{
			"file_path": p,
			"content":   "x",
		})
		if err != nil {
			t.Fatalf("Execute failed: %v", err)
		}
		if _, err := os.Stat(p); err != nil {
			t.Errorf("expected nested file created: %v", err)
		}
	})

	t.Run("overwrites existing file", func(t *testing.T) {
		p := filepath.Join(dir, "ow.txt")
		if err := os.WriteFile(p, []byte("old"), 0o644); err != nil {
			t.Fatal(err)
		}
		_, err := tool.Execute(map[string]interface{}{
			"file_path": p,
			"content":   "new",
		})
		if err != nil {
			t.Fatalf("Execute failed: %v", err)
		}
		data, _ := os.ReadFile(p)
		if string(data) != "new" {
			t.Errorf("expected overwrite to 'new', got %q", data)
		}
	})

	t.Run("missing file_path returns error", func(t *testing.T) {
		_, err := tool.Execute(map[string]interface{}{
			"content": "x",
		})
		if err == nil {
			t.Error("expected error for missing file_path, got nil")
		}
	})
}

// TestClaudeEditTool verifies exact-string edit semantics: uniqueness, replace
// counts, replace_all, and the guard against a no-op edit.
func TestClaudeEditTool(t *testing.T) {
	r := NewRegistry()

	tool, ok := r.Find("Edit")
	if !ok {
		t.Fatal("Edit tool not found in registry")
	}
	if len(tool.Parameters) == 0 {
		t.Fatal("Edit tool has empty Parameters schema")
	}

	dir := t.TempDir()

	setup := func(t *testing.T, name, content string) string {
		t.Helper()
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatalf("setup write: %v", err)
		}
		return p
	}

	t.Run("single unique replacement", func(t *testing.T) {
		p := setup(t, "a.txt", "alpha beta gamma")
		res, err := tool.Execute(map[string]interface{}{
			"file_path":  p,
			"old_string": "beta",
			"new_string": "BETA",
		})
		if err != nil {
			t.Fatalf("Execute failed: %v", err)
		}
		if !strings.Contains(res, "1 replacement") {
			t.Errorf("expected 1 replacement report, got: %q", res)
		}
		data, _ := os.ReadFile(p)
		if string(data) != "alpha BETA gamma" {
			t.Errorf("unexpected result: %q", data)
		}
	})

	t.Run("replace_all replaces every occurrence", func(t *testing.T) {
		p := setup(t, "b.txt", "x x x")
		res, err := tool.Execute(map[string]interface{}{
			"file_path":   p,
			"old_string":  "x",
			"new_string":  "y",
			"replace_all": true,
		})
		if err != nil {
			t.Fatalf("Execute failed: %v", err)
		}
		if !strings.Contains(res, "3 replacement") {
			t.Errorf("expected 3 replacements, got: %q", res)
		}
		data, _ := os.ReadFile(p)
		if string(data) != "y y y" {
			t.Errorf("unexpected result: %q", data)
		}
	})

	t.Run("ambiguous old_string without replace_all errors", func(t *testing.T) {
		p := setup(t, "c.txt", "dup dup")
		_, err := tool.Execute(map[string]interface{}{
			"file_path":  p,
			"old_string": "dup",
			"new_string": "X",
		})
		if err == nil {
			t.Error("expected error for ambiguous old_string, got nil")
		}
		// File must be unchanged after the failed edit.
		data, _ := os.ReadFile(p)
		if string(data) != "dup dup" {
			t.Errorf("file changed despite error: %q", data)
		}
	})

	t.Run("old_string not found errors", func(t *testing.T) {
		p := setup(t, "d.txt", "nothing here")
		_, err := tool.Execute(map[string]interface{}{
			"file_path":  p,
			"old_string": "zzz_absent_zzz",
			"new_string": "X",
		})
		if err == nil {
			t.Error("expected error for missing old_string, got nil")
		}
	})

	t.Run("identical old and new errors", func(t *testing.T) {
		p := setup(t, "e.txt", "same")
		_, err := tool.Execute(map[string]interface{}{
			"file_path":  p,
			"old_string": "same",
			"new_string": "same",
		})
		if err == nil {
			t.Error("expected error for identical old_string/new_string, got nil")
		}
	})

	t.Run("missing file_path errors", func(t *testing.T) {
		_, err := tool.Execute(map[string]interface{}{
			"old_string": "a",
			"new_string": "b",
		})
		if err == nil {
			t.Error("expected error for missing file_path, got nil")
		}
	})
}
