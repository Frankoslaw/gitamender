package app

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestEditorCommandAndFileRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "commit message.txt")
	if err := os.WriteFile(path, []byte("old\n"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GIT_EDITOR", "sed -i 's/old/new/'")
	if err := editorCommand(dir, path).Run(); err != nil {
		t.Fatal(err)
	}
	result := readEditedFile(path, messageField, nil)
	if result.err != nil || result.value != "new" {
		t.Fatalf("edited message = %+v", result)
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("temporary editor file still exists: %v", err)
	}
}

func TestEditorFailureDiscardsFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "field.txt")
	if err := os.WriteFile(path, []byte("original"), 0600); err != nil {
		t.Fatal(err)
	}
	result := readEditedFile(path, nameField, errors.New("editor exited"))
	if result.err == nil {
		t.Fatal("expected editor error")
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("temporary editor file still exists: %v", err)
	}
}

func TestUnchangedEditorFileLeavesFieldUnchanged(t *testing.T) {
	path := filepath.Join(t.TempDir(), "author.txt")
	if err := os.WriteFile(path, []byte("Alice\n"), 0600); err != nil {
		t.Fatal(err)
	}
	result := readEditedFile(path, nameField, nil)
	if result.err != nil || result.value != "Alice" {
		t.Fatalf("unchanged field = %+v", result)
	}
}
