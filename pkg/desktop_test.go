package muir

import (
	"errors"
	"os"
	"os/exec"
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

func assertDesktopRoot(t *testing.T, root string, want []string) {
	t.Helper()
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != len(want) {
		t.Fatalf("unexpected entries in %s: %v", root, entries)
	}
	for i, entry := range entries {
		if entry.Name() != want[i] {
			t.Fatalf("unexpected entry: %s", entry.Name())
		}
	}
}

func TestDesktopFailedGitInitCanRetry(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "demo")
	originalPath := os.Getenv("PATH")
	// Missing Git exercises the error after all files have been staged.
	t.Setenv("PATH", filepath.Join(root, "missing-bin"))
	if _, err := GenerateDesktop(dir, "", true); err == nil {
		t.Fatal("expected Git initialization failure")
	}
	if _, err := os.Lstat(dir); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("failed generation left a destination: %v", err)
	}
	assertDesktopRoot(t, root, nil)
	t.Setenv("PATH", originalPath)
	_, gitErr := exec.LookPath("git")
	// Retry with Git on normal developer/CI machines, otherwise verify
	// a retry without Git can still create the same project.
	if _, err := GenerateDesktop(dir, "", gitErr == nil); err != nil {
		t.Fatalf("retry failed: %v", err)
	}
	if gitErr == nil {
		if _, err := os.Stat(filepath.Join(dir, ".git")); err != nil {
			t.Fatalf("retry did not initialize Git: %v", err)
		}
	}
	assertDesktopRoot(t, root, []string{"demo"})
}

func TestDesktopSuccessLeavesNoStagingDirectory(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "demo")
	if _, err := GenerateDesktop(dir, "example.com/demo", false); err != nil {
		t.Fatal(err)
	}
	assertDesktopRoot(t, root, []string{"demo"})
}

func TestDesktopCollisionDuringGenerationPreserved(t *testing.T) {
	for _, existing := range []string{"empty", "nonempty"} {
		t.Run(existing, func(t *testing.T) {
			root := t.TempDir()
			dir := filepath.Join(root, "demo")
			err := stageDesktopProject(dir, func(stage string) error {
				if err := os.WriteFile(filepath.Join(stage, "main.go"), []byte("generated"), 0644); err != nil {
					return err
				}
				// Deterministically simulate a competing creator during build.
				if err := os.Mkdir(dir, 0755); err != nil {
					return err
				}
				if existing == "nonempty" {
					return os.WriteFile(filepath.Join(dir, "sentinel.txt"), []byte("keep"), 0644)
				}
				return nil
			})
			if !errors.Is(err, os.ErrExist) {
				t.Fatalf("expected collision, got %v", err)
			}
			assertDesktopRoot(t, root, []string{"demo"})
			if existing == "nonempty" {
				assertDesktopRoot(t, dir, []string{"sentinel.txt"})
				got, err := os.ReadFile(filepath.Join(dir, "sentinel.txt"))
				if err != nil || string(got) != "keep" {
					t.Fatalf("destination modified: %q, %v", got, err)
				}
			} else {
				assertDesktopRoot(t, dir, nil)
			}
		})
	}
}

func TestDesktopPublishFailureRollsBackMovedEntries(t *testing.T) {
	root := t.TempDir()
	stage := filepath.Join(root, ".forge-desktop-test")
	dir := filepath.Join(root, "demo")
	if err := os.Mkdir(stage, 0700); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"a.txt", "b.txt"} {
		if err := os.WriteFile(filepath.Join(stage, name), []byte(name), 0644); err != nil {
			t.Fatal(err)
		}
	}
	failure := errors.New("simulated move failure")
	err := publishDesktopProject(stage, dir, func(source, destination string) error {
		if filepath.Base(source) == "b.txt" {
			return failure
		}
		return os.Rename(source, destination)
	})
	if !errors.Is(err, failure) {
		t.Fatalf("expected move failure, got %v", err)
	}
	assertDesktopRoot(t, root, []string{".forge-desktop-test"})
	assertDesktopRoot(t, stage, []string{"a.txt", "b.txt"})
}
