package muir

import (
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"strings"

	"forge/templates"
)

// GenerateGRPC writes a starter without installing plugins or fetching dependencies.
func GenerateGRPC(destination, module string, initializeGit bool) (string, error) {
	if strings.TrimSpace(destination) == "" {
		return "", fmt.Errorf("project destination cannot be empty")
	}
	dir, err := filepath.Abs(destination)
	if err != nil {
		return "", err
	}
	if module == "" {
		module = filepath.Base(dir)
	}
	for _, part := range strings.Split(module, "/") {
		if !moduleSegment.MatchString(part) || strings.HasSuffix(part, ".") {
			return "", fmt.Errorf("invalid Go module path %q", module)
		}
	}
	files := []struct{ path, content string }{
		{"main.go", templates.GRPC},
		{"main_test.go", templates.GRPCTest},
		{"api/greeter.proto", templates.GRPCProto},
		{"generate.sh", templates.GRPCGenerate},
		{"go.mod", templates.GRPCModule},
		{"GRPC.md", templates.GRPCGuide},
		{".gitignore", ".tools/\n"},
	}
	for i := range files {
		file := &files[i]
		file.content, err = renderTemplate(file.path, file.content, templateData{ModulePath: module})
		if err != nil {
			return "", err
		}
		if strings.HasSuffix(file.path, ".go") {
			formatted, err := format.Source([]byte(file.content))
			if err != nil {
				return "", fmt.Errorf("format %s: %w", file.path, err)
			}
			file.content = string(formatted)
		}
	}
	// Reserve a new directory atomically; don't scaffold into existing projects.
	if err := os.Mkdir(dir, 0755); err != nil {
		return "", fmt.Errorf("create new gRPC project directory: %w", err)
	}
	if err := os.Mkdir(filepath.Join(dir, "api"), 0755); err != nil {
		return "", err
	}
	for _, f := range files {
		if err := createFileWithContent(filepath.Join(dir, f.path), f.content); err != nil {
			return "", fmt.Errorf("create %s: %w", f.path, err)
		}
	}
	if initializeGit {
		if err := Git(dir); err != nil {
			return "", err
		}
	}
	return dir, nil
}
