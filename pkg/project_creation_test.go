package muir

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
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

func TestCLIWithModulePath(t *testing.T) {
	changeToTempDir(t)
	const module = "example.com/acme/widget"
	if err := Cli(module, false); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("go", "run", ".", "--help")
	cmd.Dir = filepath.FromSlash(module)
	if output, err := cmd.CombinedOutput(); err != nil || !strings.Contains(string(output), "widget") {
		t.Fatalf("generated CLI did not run: %v\n%s", err, output)
	}
}

func TestServiceOutsideModule(t *testing.T) {
	changeToTempDir(t)
	if err := Service("my-service"); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("go", "test", filepath.Join("my-service", "my_service.service.go"))
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("generated service did not compile: %v\n%s", err, output)
	}
	if err := Service("123invalid"); err == nil {
		t.Fatal("invalid service name accepted")
	}
	if _, err := os.Stat("123invalid"); !os.IsNotExist(err) {
		t.Fatalf("invalid service name should not create a directory: %v", err)
	}
}

func TestPythonTemplatesCompile(t *testing.T) {
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("python3 is not installed")
	}
	changeToTempDir(t)
	if err := Python("script"); err != nil {
		t.Fatal(err)
	}
	if err := PythonGUI("window"); err != nil {
		t.Fatal(err)
	}
	if err := PythonClass("models", "Widget"); err != nil {
		t.Fatal(err)
	}
	classFile := filepath.Join("models", "Widget.py")
	got, err := os.ReadFile(classFile)
	if err != nil || !strings.HasPrefix(string(got), "class Widget:\n") {
		t.Fatalf("Python class name not rendered: %q, %v", got, err)
	}
	cmd := exec.Command(python, "-m", "py_compile", filepath.Join("script", "app.py"), filepath.Join("window", "app.py"), classFile)
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("generated Python did not compile: %v\n%s", err, output)
	}
}
