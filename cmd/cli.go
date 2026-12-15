package forge

import (
	"fmt"
	pkg "forge/pkg"

	"github.com/spf13/cobra"
)

// cliCmd represents the command to generate a CLI project
var cliCmd = &cobra.Command{
	Use:     "cli [name]",
	Short:   "Generate a CLI project with [name]",
	Long:    `Generate a Cobra CLI project with the provided name.`,
	Args:    cobra.ExactArgs(1),
	Aliases: []string{"c"},
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("Starting to forge....")
		if err := pkg.Cli(args[0], git); err != nil {
			return err
		}
		return setReadmeTarget(args[0])
	},
}

func init() {
	rootCmd.AddCommand(cliCmd)
}
