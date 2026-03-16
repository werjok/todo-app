package cmd

import (
	"fmt"
	"time"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(listCmd)
}

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "Show all tasks",
	Run: func(cmd *cobra.Command, args []string) {
		rows, _ := db.Query("SELECT id, text, done, priority, due_date FROM tasks")
		defer rows.Close()

		headerStyle := color.New(color.FgCyan, color.Bold)
		idStyle := color.New(color.FgYellow)
		doneStyle := color.New(color.FgGreen)
		pendingStyle := color.New(color.FgRed)
		priorityHigh := color.New(color.FgHiRed, color.Bold)

		headerStyle.Println("Tasks")
		fmt.Println("------------------------------")

		count := 0
		for rows.Next() {
			count++
			var id int
			var text string
			var done bool
			var priority string
			var dueDate string
			rows.Scan(&id, &text, &done, &priority, &dueDate)

			status := pendingStyle.Sprint("[ ]")
			if done {
				status = doneStyle.Sprintf("[X]")
			}

			if priority == "high" {
				priorityHigh.Sprint(priority)
			}

			t, err := time.Parse(time.RFC3339, dueDate)
			if err != nil {
				panic(err)
			}
			formatted := t.Format("2006-01-02 15:04:05")
			fmt.Printf("%s %s %s-20 | Priority: %-6s | Deadline: %s\n",
				idStyle.Sprintf("%d.", id),
				status, text, priority, formatted)
		}

		if count == 0 {
			fmt.Println("No tasks found.")
		}
	},
}
