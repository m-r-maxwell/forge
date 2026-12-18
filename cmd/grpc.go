package forge

import (
	"fmt"

	pkg "forge/pkg"
	"github.com/spf13/cobra"
)

func init() {
	var module string
	cmd := &cobra.Command{
		Use:   "grpc <name>",
		Short: "Generate a unary Go gRPC starter in a new directory",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			dir, err := pkg.GenerateGRPC(args[0], module, git)
			if err != nil {
				return err
			}
			if generateReadme {
				readmeTargetDir = dir
			}
			fmt.Fprintln(cmd.OutOrStdout(), "gRPC starter created. See GRPC.md in the new project for setup and testing.")
			return nil
		},
	}
	cmd.Flags().StringVar(&module, "module", "", "Go module path (defaults to the project name)")
	rootCmd.AddCommand(cmd)
}
