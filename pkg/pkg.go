package muir

import (
	"bytes"
	"fmt"
	"go/token"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"text/template"

	"forge/templates"
)

const (
	MainGoFile       = "main.go"
	ModelsFolder     = "models"
	HelpersFolder    = "helpers"
	MiddlewareFolder = "middleware"
	VenvFolder       = "venv"
	PycacheFolder    = "__pycache__"
)

type templateData struct {
	ModulePath  string
	CommandName string
}

func currentDir() (string, error) { return os.Getwd() }
func createDir(path string) error { return os.MkdirAll(path, 0755) }

func runCommand(dir, name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s %v: %w\n%s", name, args, err, output)
	}
	return nil
}

func createFileWithContent(path, content string) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if err != nil {
		return err
	}
	defer file.Close()
	_, err = file.WriteString(content)
	return err
}

func renderTemplate(name, source string, data any) (string, error) {
	tmpl, err := template.New(name).Parse(source)
	if err != nil {
		return "", err
	}
	var output bytes.Buffer
	if err := tmpl.Execute(&output, data); err != nil {
		return "", err
	}
	return output.String(), nil
}

func formatGo(dir string) error { return runCommand(dir, "go", "fmt", "./...") }

func initGoModule(dir, module string, requirements ...string) error {
	if err := runCommand(dir, "go", "mod", "init", module); err != nil {
		return err
	}
	for _, requirement := range requirements {
		if err := runCommand(dir, "go", "mod", "edit", "-require="+requirement); err != nil {
			return err
		}
	}
	return runCommand(dir, "go", "mod", "tidy")
}

func projectDir(name string) (string, error) {
	root, err := currentDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(root, name), nil
}

func Models() error {
	root, err := currentDir()
	if err != nil {
		return err
	}
	dir := filepath.Join(root, ModelsFolder)
	if err := createDir(dir); err != nil {
		return fmt.Errorf("create models directory: %w", err)
	}
	if err := createFileWithContent(filepath.Join(dir, "models.go"), templates.MDL); err != nil {
		return fmt.Errorf("create models file: %w", err)
	}
	return formatGo(dir)
}

func Cli(name string, initializeGit bool) error {
	dir, err := projectDir(name)
	if err != nil {
		return err
	}
	if err := createDir(dir); err != nil {
		return fmt.Errorf("create project directory: %w", err)
	}
	if initializeGit {
		if err := Git(dir); err != nil {
			return err
		}
	}
	main, err := renderTemplate("cli", templates.CLI, templateData{ModulePath: name, CommandName: name})
	if err != nil {
		return err
	}
	root, err := renderTemplate("cliroot", templates.CLIROOT, templateData{ModulePath: name, CommandName: filepath.Base(name)})
	if err != nil {
		return err
	}
	if err := createDir(filepath.Join(dir, "cmd")); err != nil {
		return err
	}
	if err := createFileWithContent(filepath.Join(dir, "cmd", "root.go"), root); err != nil {
		return err
	}
	if err := createFileWithContent(filepath.Join(dir, MainGoFile), main); err != nil {
		return err
	}
	if err := initGoModule(dir, name, "github.com/spf13/cobra@v1.9.1"); err != nil {
		return err
	}
	return formatGo(dir)
}

func Python(name string) error {
	dir, err := projectDir(name)
	if err != nil {
		return err
	}
	if err := createDir(dir); err != nil {
		return err
	}
	if err := runCommand(dir, "python3", "-m", "venv", VenvFolder); err != nil {
		return err
	}
	return createFileWithContent(filepath.Join(dir, "app.py"), templates.PY)
}

func PythonGUI(name string) error {
	dir, err := projectDir(name)
	if err != nil {
		return err
	}
	if err := createDir(dir); err != nil {
		return err
	}
	if err := runCommand(dir, "python3", "-m", "venv", VenvFolder); err != nil {
		return err
	}
	return createFileWithContent(filepath.Join(dir, "app.py"), templates.PYGUI)
}

func PrintStructure(out io.Writer, path, prefix string) error {
	fileInfo, err := os.Stat(path)
	if err != nil {
		return err
	}
	if !fileInfo.IsDir() {
		_, err := fmt.Fprintln(out, prefix+"└── "+fileInfo.Name())
		return err
	}
	base := filepath.Base(path)
	if strings.HasPrefix(base, ".") || base == VenvFolder || base == PycacheFolder {
		return nil
	}
	if _, err := fmt.Fprintln(out, prefix+base+"/"); err != nil {
		return err
	}
	files, err := os.ReadDir(path)
	if err != nil {
		return err
	}
	for i, file := range files {
		newPrefix := prefix
		if i == len(files)-1 {
			newPrefix += "    "
		} else {
			newPrefix += "│   "
		}
		if file.IsDir() {
			if err := PrintStructure(out, filepath.Join(path, file.Name()), newPrefix); err != nil {
				return err
			}
		} else if _, err := fmt.Fprintln(out, newPrefix+"└── "+file.Name()); err != nil {
			return err
		}
	}
	return nil
}

func Task() error {
	root, err := currentDir()
	if err != nil {
		return err
	}
	return createFileWithContent(filepath.Join(root, "Taskfile.yaml"), templates.TASK)
}

func PythonClass(dirName, className string) error {
	root, err := currentDir()
	if err != nil {
		return err
	}
	dir := filepath.Join(root, dirName)
	if err := createDir(dir); err != nil {
		return err
	}
	content, err := renderTemplate("python-class", templates.PYCLASS, struct{ ClassName string }{className})
	if err != nil {
		return err
	}
	return createFileWithContent(filepath.Join(dir, className+".py"), content)
}

func Service(name string) error {
	identifier := strings.ReplaceAll(name, "-", "_")
	if !token.IsIdentifier(identifier) || identifier == "_" {
		return fmt.Errorf("invalid service name %q: use a Go identifier (hyphens become underscores)", name)
	}
	dir, err := projectDir(name)
	if err != nil {
		return err
	}
	if err := createDir(dir); err != nil {
		return err
	}
	content, err := renderTemplate("service", templates.SERVICE, struct{ Identifier string }{identifier})
	if err != nil {
		return err
	}
	filename := identifier + ".service.go"
	if err := createFileWithContent(filepath.Join(dir, filename), content); err != nil {
		return err
	}
	return runCommand(dir, "gofmt", "-w", filename)
}
