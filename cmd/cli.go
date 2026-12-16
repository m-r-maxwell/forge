package forge

import (
	"errors"
	"fmt"
	pkg "forge/pkg"

	"github.com/spf13/cobra"
)

var cliCmd = &cobra.Command{
	Use:     "cli <destination>",
	Short:   "Generate a Cobra CLI project",
	Long:    "Generate a Cobra CLI project. By default the destination also names the Go module.",
	Args:    cobra.ExactArgs(1),
	Aliases: []string{"c"},
	RunE: func(cmd *cobra.Command, args []string) error {
		module, err := cmd.Flags().GetString("module")
		if err != nil {
			return err
		}
		if cmd.Flags().Changed("module") && module == "" {
			return errors.New("--module cannot be empty")
		}
		dryRun, err := cmd.Flags().GetBool("dry-run")
		if err != nil {
			return err
		}
		if !dryRun {
			fmt.Fprintln(cmd.OutOrStdout(), "Starting to forge....")
		}
		dir, err := pkg.GenerateCLI(args[0], pkg.CLIOptions{
			Module: module, Git: git, Readme: generateReadme, DryRun: dryRun,
		}, cmd.OutOrStdout())
		if err == nil {
			readmeTargetDir = dir
		}
		return err
	},
}

func init() {
	cliCmd.Flags().String("module", "", "Go module path (defaults to the destination argument)")
	cliCmd.Flags().Bool("dry-run", false, "Preview paths and check for collisions without writing or running Go/Git")
	rootCmd.AddCommand(cliCmd)
}
