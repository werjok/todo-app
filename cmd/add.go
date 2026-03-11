package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(addCmd)
}

var addCmd = &cobra.Command{
	Use:   "add [task]",
	Short: "Add a new task",
	Args:  cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		tasks := loadTasks()
		text := strings.Join(args, "")

		maxID := 0
		for _, task := range tasks {
			if task.ID > maxID {
				maxID = task.ID
			}
		}

		newTask := Task{
			ID:        maxID + 1,
			Text:      text,
			Completed: false,
		}

		tasks = append(tasks, newTask)
		if err := saveTasks(tasks); err != nil {
			fmt.Printf("Failed to save tasks: %v\n", err)
			return
		}
		fmt.Printf("Added task[%d]: %s\n", newTask.ID, text)
		if err := saveTasks(tasks); err != nil {
			fmt.Printf("Failed to save tasks: %v\n", err)
			return
		}
	},
}
