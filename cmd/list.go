package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(listCmd)
}

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "Show all tasks",
	Run: func(cmd *cobra.Command, args []string) {
		tasks := loadTasks()
		if len(tasks) == 0 {
			fmt.Println("No tasks found.")
		} else {
			fmt.Println("Tasks:")
			for _, task := range tasks {
				status := " "
				if task.Completed {
					status = "X"
				}
				fmt.Printf("[%s] %d: %s\n", status, task.ID, task.Text)
			}
		}
	},
}
