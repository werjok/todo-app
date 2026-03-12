package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

var priority string
var dueDate string

func init() {
	rootCmd.AddCommand(addCmd)
	addCmd.Flags().StringVarP(&priority, "priority", "p", "low", "Priority (low, medium, high)")
	addCmd.Flags().StringVarP(&dueDate, "due_date", "d", "", "Deadline (RRRR-MM-DD)")
}

var addCmd = &cobra.Command{
	Use:   "add [task]",
	Short: "Add a new task",
	Args:  cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		text := strings.Join(args, "")

		_, err := db.Exec("INSERT INTO tasks (text, done, priority, due_date) VALUES (?,?,?,?)", text, false, priority, dueDate)
		if err != nil {
			fmt.Println("Write error: ", err)
			return
		}
		fmt.Printf("Added task: %s\n", text)

	},
}
