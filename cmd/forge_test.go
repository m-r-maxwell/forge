package forge

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestGenerateReadmeDoesNotReplaceExistingFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "README.md")
	const original = "keep this README\n"
	if err := os.WriteFile(path, []byte(original), 0644); err != nil {
		t.Fatal(err)
	}
	if err := generateReadmeFile(dir, ""); !errors.Is(err, os.ErrExist) {
		t.Fatalf("expected existing-file error, got %v", err)
	}
	got, err := os.ReadFile(path)
	if err != nil || string(got) != original {
		t.Fatalf("existing README changed: %q, %v", got, err)
	}
}
