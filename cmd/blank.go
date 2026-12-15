package forge

import (
	"fmt"
	pkg "forge/pkg"

	"github.com/spf13/cobra"
)

// blankCmd represents the command to generate a blank Go project
var blankCmd = &cobra.Command{
	Use:     "blank [name]",
	Short:   "Generate a blank Go project with [name]",
	Long:    `Generate a blank Go project with the provided name, the world is your oyster.`,
	Args:    cobra.ExactArgs(1),
	Aliases: []string{"b", "new"},
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("Starting to forge....")
		if err := pkg.Blank(args[0], git); err != nil {
			return err
		}
		return setReadmeTarget(args[0])
	},
}

func init() {
	rootCmd.AddCommand(blankCmd)
}
