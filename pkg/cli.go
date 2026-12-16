package muir

import (
	"errors"
	"fmt"
	"go/format"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"forge/templates"
)

const cobraRequirement = "github.com/spf13/cobra@v1.9.1"

type CLIOptions struct {
	Module string
	Git    bool
	Readme bool
	DryRun bool
}

type cliFile struct {
	path    string
	content string
}

type cliPlan struct {
	dir, module string
	options     CLIOptions
	source      []cliFile
}

var moduleSegment = regexp.MustCompile(`^[A-Za-z0-9_~+-][A-Za-z0-9._~+-]*$`)

// Cli keeps the original positional-name behavior for existing callers.
func Cli(name string, initializeGit bool) error {
	_, err := GenerateCLI(name, CLIOptions{Git: initializeGit}, io.Discard)
	return err
}

// GenerateCLI validates the same plan for both modes. In preview mode it does
// not create directories, write files or invoke Go or Git.
func GenerateCLI(destination string, options CLIOptions, out io.Writer) (string, error) {
	plan, err := planCLI(destination, options)
	if err != nil {
		return "", err
	}
	if options.DryRun {
		if _, err := fmt.Fprintf(out, "Project: %s\nGo module: %s\n", destination, plan.module); err != nil {
			return "", err
		}
		for _, path := range plan.outputs() {
			if _, err := fmt.Fprintf(out, "  %s\n", filepath.Join(destination, path)); err != nil {
				return "", err
			}
		}
	}
	if err := plan.checkCollisions(); err != nil {
		return "", err
	}
	if options.DryRun {
		return "", nil
	}
	if err := plan.write(); err != nil {
		return "", err
	}
	return plan.dir, nil
}

func planCLI(destination string, options CLIOptions) (cliPlan, error) {
	module := options.Module
	if module == "" {
		module = destination
	}
	for _, part := range strings.Split(module, "/") {
		if !moduleSegment.MatchString(part) || strings.HasSuffix(part, ".") {
			return cliPlan{}, fmt.Errorf("invalid Go module path %q", module)
		}
	}
	if strings.TrimSpace(destination) == "" {
		return cliPlan{}, errors.New("project destination cannot be empty")
	}
	dir, err := filepath.Abs(destination)
	if err != nil {
		return cliPlan{}, err
	}
	data := templateData{ModulePath: module, CommandName: filepath.Base(dir)}
	main, err := renderTemplate("cli", templates.CLI, data)
	if err != nil {
		return cliPlan{}, err
	}
	root, err := renderTemplate("cliroot", templates.CLIROOT, data)
	if err != nil {
		return cliPlan{}, err
	}
	files := []cliFile{{MainGoFile, main}, {filepath.Join("cmd", "root.go"), root}}
	for i := range files {
		formatted, err := format.Source([]byte(files[i].content))
		if err != nil {
			return cliPlan{}, fmt.Errorf("format %s: %w", files[i].path, err)
		}
		files[i].content = string(formatted)
	}
	return cliPlan{dir: dir, module: module, options: options, source: files}, nil
}

func (p cliPlan) outputs() []string {
	paths := make([]string, 0, len(p.source)+4)
	for _, file := range p.source {
		paths = append(paths, file.path)
	}
	paths = append(paths, "go.mod", "go.sum")
	if p.options.Readme {
		paths = append(paths, "README.md")
	}
	if p.options.Git {
		paths = append(paths, ".git")
	}
	return paths
}

func (p cliPlan) checkCollisions() error {
	// Walk parent directories first so a blocking non-directory is reported
	// once and never mistaken for a missing output file.
	var dirs []string
	for dir := p.dir; ; dir = filepath.Dir(dir) {
		dirs = append(dirs, dir)
		if filepath.Dir(dir) == dir {
			break
		}
	}
	for i := len(dirs) - 1; i >= 0; i-- {
		if err := checkCLIDirectory(dirs[i]); err != nil {
			return err
		}
	}
	if err := checkCLIDirectory(filepath.Join(p.dir, "cmd")); err != nil {
		return err
	}
	var collisions []error
	for _, path := range p.outputs() {
		full := filepath.Join(p.dir, path)
		if _, err := os.Lstat(full); err == nil {
			collisions = append(collisions, fmt.Errorf("collision: %s already exists", full))
		} else if !os.IsNotExist(err) {
			collisions = append(collisions, fmt.Errorf("check %s: %w", full, err))
		}
	}
	return errors.Join(collisions...)
}

func checkCLIDirectory(dir string) error {
	info, err := os.Stat(dir)
	if err == nil {
		if info.IsDir() {
			return nil
		}
		return fmt.Errorf("collision: %s is not a directory", dir)
	}
	if os.IsNotExist(err) {
		if _, linkErr := os.Lstat(dir); os.IsNotExist(linkErr) {
			return nil
		}
	}
	return fmt.Errorf("check directory %s: %w", dir, err)
}

func (p cliPlan) write() error {
	for _, file := range p.source {
		path := filepath.Join(p.dir, file.path)
		if err := createDir(filepath.Dir(path)); err != nil {
			return fmt.Errorf("create directory for %s: %w", path, err)
		}
		if err := createFileWithContent(path, file.content); err != nil {
			return fmt.Errorf("create %s: %w", path, err)
		}
	}
	if p.options.Git {
		if err := Git(p.dir); err != nil {
			return err
		}
	}
	return initGoModule(p.dir, p.module, cobraRequirement)
}
