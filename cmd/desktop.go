package forge

import (
	"fmt"
	pkg "forge/pkg"
	"github.com/spf13/cobra"
)

func init() {
	var module string
	cmd := &cobra.Command{
		Use: "desktop <name>", Short: "Generate a minimal Wails v3 desktop app", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			dir, err := pkg.GenerateDesktop(args[0], module, git)
			if err != nil {
				return err
			}
			if generateReadme {
				readmeTargetDir = dir
			}
			fmt.Fprintln(cmd.OutOrStdout(), "Desktop starter created. See DESKTOP.md for setup and testing.")
			return nil
		},
	}
	cmd.Flags().StringVar(&module, "module", "", "Go module path (defaults to the project name)")
	rootCmd.AddCommand(cmd)
}
