package cmd

import (
	"database/sql"

	"github.com/spf13/cobra"
	_ "modernc.org/sqlite"
)

type Task struct {
	ID        int    `json:"id"`
	Text      string `json:"text"`
	Completed bool   `json:"completed"`
}

var db *sql.DB

var rootCmd = &cobra.Command{
	Use:   "todo",
	Short: "A simple To-Do list CLI",
}

func Execute() error {
	var err error
	db, err = sql.Open("sqlite", "tasks.db")
	if err != nil {
		return err
	}
	defer db.Close()
	statement, _ := db.Prepare("CREATE TABLE IF NOT EXISTS tasks(id INTEGER PRIMARY KEY AUTOINCREMENT, text TEXT, done BOOLEAN)")
	statement.Exec()
	if err := rootCmd.Execute(); err != nil {
		return err
	}
	return nil
}
