package muir

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGenerateDesktop(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "demo")
	t.Setenv("PATH", "")
	got, err := GenerateDesktop(dir, "example.com/demo", false)
	if err != nil || got != dir {
		t.Fatalf("GenerateDesktop=%q %v", got, err)
	}
	for path, want := range map[string]string{
		"go.mod":            "module example.com/demo",
		"main.go":           "application.BundledAssetFileServer",
		"service.go":        "Hello from Go",
		"service_test.go":   "TestPing",
		"assets/index.html": "app.js",
		"assets/app.js":     "main.DesktopService.Ping",
		"assets/style.css":  "color-scheme:dark",
		"Taskfile.yaml":     "go build",
		"DESKTOP.md":        "No Node",
		".gitignore":        "bin/",
	} {
		raw, err := os.ReadFile(filepath.Join(dir, path))
		if err != nil || !strings.Contains(string(raw), want) {
			t.Errorf("%s missing %q: %v", path, want, err)
		}
	}
	before, _ := os.ReadFile(filepath.Join(dir, "go.mod"))
	if _, err := GenerateDesktop(dir, "other", false); err == nil {
		t.Fatal("overwrote existing directory")
	}
	after, _ := os.ReadFile(filepath.Join(dir, "go.mod"))
	if string(before) != string(after) {
		t.Fatal("existing module changed")
	}
}
func TestDesktopInvalidModule(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "demo")
	if _, err := GenerateDesktop(dir, "invalid module", false); err == nil {
		t.Fatal("accepted invalid module")
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatalf("destination created: %v", err)
	}
}
func TestDesktopDefaultModule(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "demo")
	if _, err := GenerateDesktop(dir, "", false); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(dir, "go.mod"))
	if err != nil || !strings.Contains(string(b), "module demo\n") {
		t.Fatalf("unexpected module %q: %v", b, err)
	}
}
