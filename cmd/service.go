package forge

import (
	"fmt"
	pkg "forge/pkg"

	"github.com/spf13/cobra"
)

// serviceCmd represents the command to generate a service
var serviceCmd = &cobra.Command{
	Use:     "service [name]",
	Short:   "Generate a service",
	Long:    `Generate a service with the provided name.`,
	Aliases: []string{"s"},
	Args:    cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("Starting to forge....")
		if err := pkg.Service(args[0]); err != nil {
			return err
		}
		return setReadmeTarget(args[0])
	},
}

func init() {
	rootCmd.AddCommand(serviceCmd)
}
