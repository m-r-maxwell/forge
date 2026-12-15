package forge

import (
	"fmt"
	pkg "forge/pkg"

	"github.com/spf13/cobra"
)

// modelsCmd represents the command to generate a models folder and file
var modelsCmd = &cobra.Command{
	Use:     "models",
	Short:   "Generate a models folder and file",
	Aliases: []string{"m"},
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("Starting to forge....")
		return pkg.Models()
	},
}

func init() {
	rootCmd.AddCommand(modelsCmd)
}
