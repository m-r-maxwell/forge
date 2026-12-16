package muir

import (
	"bytes"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestCLIPreviewDoesNotWriteOrRunTools(t *testing.T) {
	changeToTempDir(t)
	t.Setenv("PATH", t.TempDir())
	var out bytes.Buffer
	dir, err := GenerateCLI("outer/sample", CLIOptions{
		Module: "example.com/team/different", Git: true, Readme: true, DryRun: true,
	}, &out)
	if err != nil || dir != "" {
		t.Fatalf("preview returned %q, %v", dir, err)
	}
	for _, want := range []string{"example.com/team/different", "main.go", filepath.Join("cmd", "root.go"), "go.mod", "go.sum", "README.md", ".git"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("preview missing %q: %s", want, out.String())
		}
	}
	if entries, err := os.ReadDir("."); err != nil || len(entries) != 0 {
		t.Fatalf("preview changed the working directory contents: %v, %v", entries, err)
	}
}

func TestCLIReportsCollisionsBeforeWriting(t *testing.T) {
	changeToTempDir(t)
	for _, dir := range []string{"project", "project/cmd"} {
		if err := os.Mkdir(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"go.sum", "README.md", "cmd/root.go"} {
		if err := os.WriteFile(filepath.Join("project", name), []byte("keep"), 0644); err != nil {
			t.Fatal(err)
		}
	}
	for _, preview := range []bool{true, false} {
		_, err := GenerateCLI("project", CLIOptions{Readme: true, Git: true, DryRun: preview}, io.Discard)
		if err == nil {
			t.Fatal("expected collisions")
		}
		for _, name := range []string{"go.sum", "README.md", "root.go"} {
			if !strings.Contains(err.Error(), name) {
				t.Errorf("missing collision for %s: %v", name, err)
			}
		}
	}
	for _, name := range []string{"main.go", "go.mod", ".git"} {
		if _, err := os.Stat(filepath.Join("project", name)); !os.IsNotExist(err) {
			t.Errorf("wrote %s despite collisions: %v", name, err)
		}
	}
	for _, name := range []string{"go.sum", "README.md", "cmd/root.go"} {
		content, err := os.ReadFile(filepath.Join("project", name))
		if err != nil || string(content) != "keep" {
			t.Errorf("changed %s: %q, %v", name, content, err)
		}
	}
}

func TestCLISeparateDestinationAndModule(t *testing.T) {
	changeToTempDir(t)
	dir, err := GenerateCLI(filepath.Join("projects", "local-cli"), CLIOptions{
		Module: "example.com/team/remote-name/v2",
	}, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	goMod, err := os.ReadFile(filepath.Join(dir, "go.mod"))
	if err != nil || !strings.HasPrefix(string(goMod), "module example.com/team/remote-name/v2\n") {
		t.Fatalf("unexpected module: %s, %v", goMod, err)
	}
	cmd := exec.Command("go", "run", ".", "--help")
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil || !strings.Contains(string(out), "local-cli") {
		t.Fatalf("generated CLI did not use the destination name: %v\n%s", err, out)
	}
}
