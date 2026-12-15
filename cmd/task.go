package forge

import (
	"fmt"
	pkg "forge/pkg"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/spf13/cobra"
)

var listTasks bool

var taskCmd = &cobra.Command{
	Use:   "task",
	Short: "Create a default Taskfile.yaml for your project",
	Long:  `Creates a default Taskfile.yaml in the current directory if it does not exist.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		taskfilePath := filepath.Join(".", "Taskfile.yaml")
		if listTasks {
			if _, err := os.Stat(taskfilePath); err != nil {
				if os.IsNotExist(err) {
					return fmt.Errorf("no Taskfile.yaml; run 'forge task' to create one")
				}
				return err
			}
			out, err := exec.Command("task", "--list").CombinedOutput()
			if err != nil {
				return fmt.Errorf("list tasks: %w: %s", err, out)
			}
			_, err = cmd.OutOrStdout().Write(out)
			return err
		}
		if _, err := os.Stat(taskfilePath); err == nil {
			fmt.Println("Taskfile.yaml already exists.")
			return nil
		}
		if err := pkg.Task(); err != nil {
			return err
		}
		fmt.Println("Created Taskfile.yaml.")
		return nil
	},
}

func init() {
	taskCmd.Flags().BoolVarP(&listTasks, "list", "l", false, "List tasks in Taskfile.yaml")
	rootCmd.AddCommand(taskCmd)
}
