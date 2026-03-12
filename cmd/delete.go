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
		res, err := db.Exec("DELETE FROM tasks WHERE id = ?", id)
		if err != nil {
			fmt.Println("delete query error", err)
		}
		rowsAffected, err := res.RowsAffected()
		if err != nil {
			fmt.Println("rowsAffected error", err)
			return
		}
		if rowsAffected == 0 {
			fmt.Printf("Task with ID %d not found.\n", id)
		} else {
			fmt.Printf("Deleted task with ID: %d\n", id)
		}
	},
}
