package forge

import (
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestGenerateTestFiles(t *testing.T) {
	root := t.TempDir()
	files := map[string]string{
		"go.mod":                      "module example.test/fixture\n\ngo 1.23\n",
		"one.go":                      "package actualname\n",
		"two.go":                      "package actualname\n",
		"sub/source.go":               "package differentname\n",
		"covered/source.go":           "package covered\n",
		"covered/source_test.go":      "package covered\n",
		".hidden/source.go":           "package hidden\n",
		"vendor/dependency/source.go": "package dependency\n",
		"testdata/example/source.go":  "package example\n",
		"nested/go.mod":               "module example.test/other\n\ngo 1.23\n",
		"nested/source.go":            "package nested\n",
	}
	for path, content := range files {
		path = filepath.Join(root, filepath.FromSlash(path))
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
	for range 2 {
		if err := generateTestFiles(root, io.Discard); err != nil {
			t.Fatal(err)
		}
	}
	for _, dir := range []string{".", "sub"} {
		if _, err := os.Stat(filepath.Join(root, dir, "forge_generated_test.go")); err != nil {
			t.Fatal(err)
		}
	}
	for _, dir := range []string{"covered", ".hidden", "vendor/dependency", "testdata/example", "nested"} {
		if _, err := os.Stat(filepath.Join(root, dir, "forge_generated_test.go")); !os.IsNotExist(err) {
			t.Fatalf("unexpected stub under %s: %v", dir, err)
		}
	}
	existing, err := os.ReadFile(filepath.Join(root, "covered", "source_test.go"))
	if err != nil || string(existing) != files["covered/source_test.go"] {
		t.Fatalf("existing test changed: %q, %v", existing, err)
	}
	cmd := exec.Command("go", "test", "./...")
	cmd.Dir = root
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("generated tests did not compile: %v\n%s", err, output)
	}
}
