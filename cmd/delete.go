package cmd

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(deleteCmd)
}

var deleteCmd = &cobra.Command{
	Use:   "delete [ID]",
	Short: "Delete task by ID",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		id, err := strconv.Atoi(args[0])
		if err != nil {
			fmt.Println("Error: ID must be a number")
			return
		}
		tasks := loadTasks()
		index := -1
		for i, task := range tasks {
			if task.ID == id {
				index = i
				break
			}
		}
		if index != -1 {
			tasks = append(tasks[:index], tasks[index+1:]...)
			if err := saveTasks(tasks); err != nil {
				fmt.Printf("Failed to save tasks: %v\n", err)
				return
			}
			fmt.Printf("Deleted task with ID: %d\n", id)
		} else {
			fmt.Printf("Task with ID %d not found.\n", id)
		}
	},
}
