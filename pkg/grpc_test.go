package muir

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGenerateGRPC(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "greeter")
	t.Setenv("PATH", "")
	got, err := GenerateGRPC(dir, "example.com/demo/greeter", false)
	if err != nil || got != dir {
		t.Fatalf("GenerateGRPC = %q, %v", got, err)
	}
	for path, want := range map[string]string{
		"go.mod":            "module example.com/demo/greeter",
		"main.go":           "example.com/demo/greeter/api",
		"main_test.go":      "NewGreeterClient",
		"api/greeter.proto": "example.com/demo/greeter/api;api",
		"generate.sh":       "require_version protoc",
		"GRPC.md":           "go test ./...",
		".gitignore":        ".tools/",
	} {
		content, err := os.ReadFile(filepath.Join(dir, path))
		if err != nil || !strings.Contains(string(content), want) {
			t.Errorf("%s missing %q: %v", path, want, err)
		}
	}
	if _, err := GenerateGRPC(dir, "another", false); err == nil {
		t.Fatal("expected an error for an existing destination")
	}
	content, err := os.ReadFile(filepath.Join(dir, "go.mod"))
	if err != nil || !strings.Contains(string(content), "module example.com/demo/greeter") {
		t.Fatalf("existing module was changed: %v", err)
	}
}

func TestGenerateGRPCRejectsInvalidModuleBeforeWriting(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "invalid")
	if _, err := GenerateGRPC(dir, "invalid module", false); err == nil {
		t.Fatal("expected invalid module error")
	}
	if _, err := os.Lstat(dir); !os.IsNotExist(err) {
		t.Fatalf("destination exists: %v", err)
	}
}
