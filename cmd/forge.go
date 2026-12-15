package forge

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"
)

// forge.go defines the root command for the Forge CLI tool

const asciiArt = `
_______   ______   .______        _______  _______
|   ____| /  __  \  |   _  \      /  _____||   ____|
|  |__   |  |  |  | |  |_)  |    |  |  __  |  |__
|   __|  |  |  |  | |      /     |  | |_ | |   __|
|  |     |  '--'  | |  |\  \----.|  |__| | |  |____
|__|      \______/  | _| '._____| \______| |_______|
`

var version = "0.0.7"

var git bool
var generateReadme bool
var readmeTargetDir string

var rootCmd = &cobra.Command{
	Use:     "forge",
	Version: version,
	Short:   "Forge is a CLI tool for generating Go and Python projects",
	Long:    `Forge is a CLI tool for generating Go and Python projects of various types. Currently supported types are blank, web, or cli and python gui.`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Print(asciiArt)
		cmd.Help()
	},
}

func init() {
	rootCmd.Flags().BoolP("version", "v", false, "Print the version number of forge")
	rootCmd.PersistentFlags().BoolVarP(&generateReadme, "readme", "r", false, "Generate a README.md file after executing the command")
	rootCmd.PersistentFlags().BoolVarP(&git, "git", "g", false, "Initialize a git repository")
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println("Error:", err)
		os.Exit(1)
	}

	// Check if the --readme flag is set
	if generateReadme && readmeTargetDir != "" {
		if err := generateReadmeFile(readmeTargetDir, ""); err != nil {
			fmt.Fprintln(os.Stderr, "Error:", err)
			os.Exit(1)
		}
	}
}

// generateReadmeFile is shared by doc and the project generators.
func generateReadmeFile(dir, name string) error {
	if name == "" {
		name = filepath.Base(dir)
	}
	_, gitErr := os.Stat(filepath.Join(dir, ".git"))
	if gitErr != nil && !os.IsNotExist(gitErr) {
		return fmt.Errorf("check Git status: %w", gitErr)
	}

	file, err := os.OpenFile(filepath.Join(dir, "README.md"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if err != nil {
		return fmt.Errorf("create README.md: %w", err)
	}
	defer file.Close()

	content := `# ` + name + `

This project was generated using the Forge CLI tool.

## Metadata

- Version: ` + version + `
- Git initialized: ` + fmt.Sprintf("%v", gitErr == nil) + `
- Generated on: ` + time.Now().Format("January 2, 2006") + `

`
	_, err = file.WriteString(content)
	if err != nil {
		return fmt.Errorf("write README.md: %w", err)
	}

	fmt.Println("README.md generated successfully!")
	return nil
}

func setReadmeTarget(projectDir string) error {
	root, err := os.Getwd()
	if err != nil {
		return err
	}
	readmeTargetDir = filepath.Join(root, projectDir)
	return nil
}
