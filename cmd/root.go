package cmd

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

type Task struct {
	ID        int    `json:"id"`
	Text      string `json:"text"`
	Completed bool   `json:"completed"`
}

const filePath = "tasks.json"

var rootCmd = &cobra.Command{
	Use:   "todo",
	Short: "A simple To-Do list CLI",
}

func Execute() error {
	return rootCmd.Execute()
}

func loadTasks() []Task {
	data, err := os.ReadFile(filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return []Task{}
		}
		fmt.Printf("Error loading tasks: %v\n", err)
		return []Task{}
	}

	var tasks []Task
	err = json.Unmarshal(data, &tasks)
	if err != nil {
		fmt.Printf("Error parsing tasks: %v\n", err)
		return []Task{}
	}

	return tasks
}

func saveTasks(tasks []Task) error {
	data, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return err
	}

	err = os.WriteFile(filePath, data, 0644)
	if err != nil {
		return err
	}

	return nil
}
