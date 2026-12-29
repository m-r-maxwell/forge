package muir

import (
	"fmt"
	"forge/templates"
	"go/format"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// GenerateDesktop creates a static-asset Wails starter without installing tools.
func GenerateDesktop(destination, module string, initializeGit bool) (string, error) {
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
	type file struct{ path, content string }
	files := []file{}
	err = fs.WalkDir(templates.Desktop, "desktop", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		raw, err := templates.Desktop.ReadFile(path)
		if err != nil {
			return err
		}
		name := strings.TrimSuffix(strings.TrimPrefix(path, "desktop/"), ".tmpl")
		content, err := renderTemplate(name, string(raw), templateData{ModulePath: module})
		if err != nil {
			return err
		}
		if strings.HasSuffix(name, ".go") {
			formatted, err := format.Source([]byte(content))
			if err != nil {
				return fmt.Errorf("format %s: %w", name, err)
			}
			content = string(formatted)
		}
		files = append(files, file{name, content})
		return nil
	})
	if err != nil {
		return "", err
	}
	if err := os.Mkdir(dir, 0755); err != nil {
		return "", fmt.Errorf("create new desktop project directory: %w", err)
	}
	for _, f := range files {
		path := filepath.Join(dir, f.path)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			return "", err
		}
		if err := createFileWithContent(path, f.content); err != nil {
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
