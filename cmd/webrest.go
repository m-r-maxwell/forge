package forge

import (
	"fmt"
	pkg "forge/pkg"

	"github.com/spf13/cobra"
)

// restCmd represents the command to generate a RESTful API project
var restCmd = &cobra.Command{
	Use:     "rest [name]",
	Short:   "Generate a RESTful API project with provided [name]",
	Args:    cobra.ExactArgs(1),
	Long:    `Generate a RESTful API project with the provided name using the standard library net/http.`,
	Aliases: []string{"r"},
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("Starting to forge....")
		if err := pkg.Rest(args[0], git); err != nil {
			return err
		}
		return setReadmeTarget(args[0])
	},
}

func init() {
	rootCmd.AddCommand(restCmd)
}
