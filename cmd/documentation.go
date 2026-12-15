package forge

import (
	"os"

	"github.com/spf13/cobra"
)

var docName string

var docCmd = &cobra.Command{
	Use:   "doc",
	Short: "Generate a README.md file for the project",
	Long:  "Generate a basic README.md with project metadata without replacing an existing file.",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		dir, err := os.Getwd()
		if err != nil {
			return err
		}
		return generateReadmeFile(dir, docName)
	},
}

func init() {
	docCmd.Flags().StringVarP(&docName, "name", "n", "", "Specify a custom project name for the README")
	rootCmd.AddCommand(docCmd)
}
