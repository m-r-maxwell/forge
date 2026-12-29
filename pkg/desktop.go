package muir

import (
	"errors"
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
	if err := stageDesktopProject(dir, func(stage string) error {
		for _, f := range files {
			path := filepath.Join(stage, f.path)
			if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
				return err
			}
			if err := createFileWithContent(path, f.content); err != nil {
				return fmt.Errorf("create %s: %w", f.path, err)
			}
		}
		if initializeGit {
			return Git(stage)
		}
		return nil
	}); err != nil {
		return "", err
	}
	return dir, nil
}

// stageDesktopProject builds beside the destination on the same filesystem.
// On returned failures it removes only its own temporary directory.
func stageDesktopProject(dir string, build func(string) error) (err error) {
	if _, err := os.Lstat(dir); err == nil {
		return fmt.Errorf("desktop project destination %q: %w", dir, os.ErrExist)
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("inspect desktop project destination: %w", err)
	}
	stage, err := os.MkdirTemp(filepath.Dir(dir), ".forge-desktop-")
	if err != nil {
		return fmt.Errorf("create desktop staging directory: %w", err)
	}
	defer func() {
		if cleanupErr := os.RemoveAll(stage); cleanupErr != nil {
			err = errors.Join(err, fmt.Errorf("remove desktop staging directory %q: %w", stage, cleanupErr))
		}
	}()
	if err := build(stage); err != nil {
		return err
	}
	return publishDesktopProject(stage, dir, os.Rename)
}

// Reserve the destination atomically so a concurrent generator cannot
// replace even an empty directory. Move the completely staged top-level
// entries into that reservation using portable same-filesystem renames.
// A returned publication error rolls back the entries already moved.
func publishDesktopProject(stage, dir string, move func(string, string) error) (err error) {
	entries, err := os.ReadDir(stage)
	if err != nil {
		return fmt.Errorf("list desktop staging directory: %w", err)
	}
	if err := os.Mkdir(dir, 0755); err != nil {
		return fmt.Errorf("reserve desktop project destination: %w", err)
	}
	var moved []string
	defer func() {
		if err == nil {
			return
		}
		for i := len(moved) - 1; i >= 0; i-- {
			name := moved[i]
			if rollbackErr := os.Rename(filepath.Join(dir, name), filepath.Join(stage, name)); rollbackErr != nil {
				err = errors.Join(err, fmt.Errorf("roll back %s: %w", name, rollbackErr))
			}
		}
		// Only remove the empty reservation. Unrelated contents are not deleted.
		if cleanupErr := os.Remove(dir); cleanupErr != nil {
			err = errors.Join(err, fmt.Errorf("remove empty desktop reservation: %w", cleanupErr))
		}
	}()
	for _, entry := range entries {
		name := entry.Name()
		dst := filepath.Join(dir, name)
		if _, statErr := os.Lstat(dst); statErr == nil {
			return fmt.Errorf("desktop project entry %q: %w", dst, os.ErrExist)
		} else if !errors.Is(statErr, os.ErrNotExist) {
			return fmt.Errorf("inspect desktop project entry: %w", statErr)
		}
		if err := move(filepath.Join(stage, name), dst); err != nil {
			return fmt.Errorf("publish desktop project entry %q: %w", name, err)
		}
		moved = append(moved, name)
	}
	return nil
}
