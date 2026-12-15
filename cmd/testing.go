package forge

import (
	"fmt"
	"go/build"
	"go/parser"
	"go/token"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
)

var testCmd = &cobra.Command{
	Use:   "test",
	Short: "Generate boilerplate test files for Go projects",
	Long:  "Generate one stub for each Go package directory that does not already have tests.",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		return generateTestFiles(".", cmd.OutOrStdout())
	},
}

func generateTestFiles(root string, out io.Writer) error {
	root = filepath.Clean(root)
	return filepath.WalkDir(root, func(dir string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil || !entry.IsDir() {
			return walkErr
		}
		if dir != root {
			name := entry.Name()
			if strings.HasPrefix(name, ".") || name == "vendor" || name == "testdata" || name == "venv" || name == "__pycache__" {
				return filepath.SkipDir
			}
			if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
				return filepath.SkipDir
			} else if !os.IsNotExist(err) {
				return err
			}
		}
		files, err := os.ReadDir(dir)
		if err != nil {
			return err
		}
		for _, file := range files {
			if strings.HasSuffix(file.Name(), "_test.go") {
				return nil
			}
		}

		var pkgName string
		for _, file := range files {
			name := file.Name()
			if !file.Type().IsRegular() || !strings.HasSuffix(name, ".go") {
				continue
			}
			matches, err := build.Default.MatchFile(dir, name)
			if err != nil {
				return err
			}
			if !matches {
				continue
			}
			source, err := parser.ParseFile(token.NewFileSet(), filepath.Join(dir, name), nil, parser.PackageClauseOnly)
			if err != nil {
				return err
			}
			if pkgName != "" && source.Name.Name != pkgName {
				return fmt.Errorf("multiple Go package names in %s", dir)
			}
			pkgName = source.Name.Name
		}
		if pkgName == "" {
			return nil
		}

		path := filepath.Join(dir, "forge_generated_test.go")
		file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
		if err != nil {
			return fmt.Errorf("create test stub: %w", err)
		}
		_, err = fmt.Fprintf(file, "package %s\n\nimport \"testing\"\n\nfunc TestPlaceholder(t *testing.T) {\n\t// Add your tests here.\n}\n", pkgName)
		closeErr := file.Close()
		if err != nil {
			return err
		}
		if closeErr != nil {
			return closeErr
		}
		fmt.Fprintln(out, "Created:", path)
		return nil
	})
}

func init() {
	rootCmd.AddCommand(testCmd)
}
