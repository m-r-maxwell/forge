package muir

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestGoProjectTemplatesCompile(t *testing.T) {
	tests := []struct {
		name     string
		generate func(string, bool) error
	}{
		{name: "blank", generate: Blank},
		{name: "rest", generate: Rest},
		{name: "cli", generate: Cli},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			changeToTempDir(t)
			if err := tt.generate("sample", false); err != nil {
				t.Fatalf("generate %s project: %v", tt.name, err)
			}
			projectDir := filepath.Join(".", "sample")
			cmd := exec.Command("go", "test", "./...")
			cmd.Dir = projectDir
			if output, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("generated %s project does not compile: %v\n%s", tt.name, err, output)
			}
		})
	}
}

func TestBlankDoesNotChangeWorkingDirectory(t *testing.T) {
	root := t.TempDir()
	changeWorkingDirectory(t, root)
	if err := Blank("sample", false); err != nil {
		t.Fatal(err)
	}
	wd, err := currentDir()
	if err != nil {
		t.Fatal(err)
	}
	wdInfo, err := os.Stat(wd)
	if err != nil {
		t.Fatal(err)
	}
	rootInfo, err := os.Stat(root)
	if err != nil {
		t.Fatal(err)
	}
	if !os.SameFile(wdInfo, rootInfo) {
		t.Fatalf("working directory changed: got %q, want %q", wd, root)
	}
}

func changeToTempDir(t *testing.T) {
	t.Helper()
	changeWorkingDirectory(t, t.TempDir())
}

func changeWorkingDirectory(t *testing.T, dir string) {
	t.Helper()
	originalDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(originalDir); err != nil {
			t.Errorf("restore working directory: %v", err)
		}
	})
}
