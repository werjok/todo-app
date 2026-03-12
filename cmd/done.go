package cmd

import (
	"database/sql"
	"fmt"
	"strconv"

	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(doneCmd)
}

var doneCmd = &cobra.Command{
	Use:   "done [ID]",
	Short: "Mark task as done by ID",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		id, err := strconv.Atoi(args[0])
		if err != nil {
			fmt.Println("Error: ID must be a number")
			return
		}

		query := "SELECT done FROM tasks WHERE id = ?"
		var done bool
		err = db.QueryRow(query, id).Scan(&done)
		if err != nil {
			if err == sql.ErrNoRows {
				fmt.Printf("Task with ID %d not found\n", id)
				return
			} else {
				fmt.Println("query row error", err)
				return
			}
		}

		if done {
			fmt.Printf("Task with ID %d already marked as done\n", id)
			return
		}

		res, err := db.Exec("UPDATE tasks SET done = ? WHERE id = ?", true, id)
		if err != nil {
			fmt.Println("update query error", err)
			return
		}

		rowsAffected, err := res.RowsAffected()
		if err != nil {
			fmt.Println("rowsAffected error", err)
			return
		}

		if rowsAffected == 0 {
			fmt.Printf("Task with ID %d not found.\n", id)
		} else {
			fmt.Printf("Marked task with ID %d as done.\n", id)
		}
	},
}
