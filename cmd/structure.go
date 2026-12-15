package forge

import (
	pkg "forge/pkg"
	"path/filepath"

	"github.com/spf13/cobra"
)

// structureCmd represents the command to generate a project structure
var structureCmd = &cobra.Command{
	Use:     "structure [path]",
	Short:   "Generate a project structure at [path]",
	Long:    `Generate a project structure at the provided path, to make it easier to share.`,
	Args:    cobra.MaximumNArgs(1),
	Aliases: []string{"st", "struct"},
	RunE: func(cmd *cobra.Command, args []string) error {
		path := "."
		if len(args) > 0 {
			path = args[0]
		}
		path, err := filepath.Abs(path)
		if err != nil {
			return err
		}
		return pkg.PrintStructure(cmd.OutOrStdout(), path, "")
	},
}

func init() {
	rootCmd.AddCommand(structureCmd)
}
