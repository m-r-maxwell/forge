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
				fmt.Println("Taskfile.yaml does not exist. Use --init to create one.")
				return nil
			}
			out, err := exec.Command("task", "--list").Output()
			if err != nil {
				fmt.Println("Error listing tasks:", err)
				return nil
			}
			fmt.Println(string(out))
			return nil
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
