package muir

import (
	"fmt"
	"path/filepath"

	"forge/templates"
)

func Blank(name string, initializeGit bool) error {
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
	if err := createFileWithContent(filepath.Join(dir, MainGoFile), templates.BLANK); err != nil {
		return err
	}
	if err := initGoModule(dir, name); err != nil {
		return err
	}
	return formatGo(dir)
}

func Rest(name string, initializeGit bool) error {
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
	for path, content := range map[string]string{
		filepath.Join(MiddlewareFolder, "middleware.go"): templates.MW,
		filepath.Join(ModelsFolder, "models.go"):         templates.MDL,
		MainGoFile:                                       templates.WEB,
	} {
		fullPath := filepath.Join(dir, path)
		if err := createDir(filepath.Dir(fullPath)); err != nil {
			return err
		}
		if err := createFileWithContent(fullPath, content); err != nil {
			return err
		}
	}
	if err := createDir(filepath.Join(dir, HelpersFolder)); err != nil {
		return err
	}
	if err := initGoModule(dir, name); err != nil {
		return err
	}
	return formatGo(dir)
}
