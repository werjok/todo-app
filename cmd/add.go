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
		text := strings.Join(args, "")

		_, err := db.Exec("INSERT INTO tasks (text, done) VALUES (?,?)", text, false)
		if err != nil {
			fmt.Println("Write error: ", err)
			return
		}
		fmt.Printf("Added task: %s\n", text)

	},
}
