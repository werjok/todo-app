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
		rows, _ := db.Query("SELECT id, text, done FROM tasks")
		defer rows.Close()

		count := 0
		for rows.Next() {
			count++
			var id int
			var text string
			var done bool
			rows.Scan(&id, &text, &done)

			status := "[ ]"
			if done {
				status = "[X]"
			}

			fmt.Printf("%s %d: %s\n", status, id, text)
		}

		if count == 0 {
			fmt.Println("No tasks found.")
		}
	},
}
