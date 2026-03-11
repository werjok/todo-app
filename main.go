package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
)

type Task struct {
	ID        int    `json:"id"`
	Text      string `json:"text"`
	Completed bool   `json:"completed"`
}

const filePath = "tasks.json"

func main() {
	addText := flag.String("add", "", "Add a new task")
	listAll := flag.Bool("list", false, "List all tasks")
	deleteTask := flag.Int("delete", -1, "Delete a task by ID")
	doneTask := flag.Int("done", -1, "Mark a task as done")
	flag.Parse()

	tasks := loadTasks()

	if *addText != "" {
		maxID := 0
		for _, task := range tasks {
			if task.ID > maxID {
				maxID = task.ID
			}
		}

		newTask := Task{
			ID:        maxID + 1,
			Text:      *addText,
			Completed: false,
		}

		tasks = append(tasks, newTask)
		if err := saveTasks(tasks); err != nil {
			fmt.Printf("Failed to save tasks: %v\n", err)
			return
		}
		fmt.Printf("Added task[%d]: %s\n", newTask.ID, *addText)
	} else if *listAll {
		if len(tasks) == 0 {
			fmt.Println("No tasks found.")
		} else {
			fmt.Println("Tasks:")
			for _, task := range tasks {
				status := " "
				if task.Completed {
					status = "X"
				}
				fmt.Printf("[%s] %d: %s\n", status, task.ID, task.Text)
			}
		}
	} else if *deleteTask > 0 {
		index := -1
		for i, task := range tasks {
			if task.ID == *deleteTask {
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
			fmt.Printf("Deleted task with ID: %d\n", *deleteTask)
		} else {
			fmt.Printf("Task with ID %d not found.\n", *deleteTask)
		}
	} else if *doneTask > 0 {
		index := -1
		for i, task := range tasks {
			if task.ID == *doneTask {
				index = i
				break
			}
		}
		if index != -1 {
			tasks[index].Completed = true
			if err := saveTasks(tasks); err != nil {
				fmt.Printf("Failed to save tasks: %v\n", err)
				return
			}
			fmt.Printf("Marked task with ID %d as done.\n", *doneTask)
		} else {
			fmt.Printf("Task with ID %d not found.\n", *doneTask)
		}
	} else {
		fmt.Println("Usage:")
		fmt.Println("  -add \"Task description\"  Add a new task")
		fmt.Println("  -list                      List all tasks")
		fmt.Println("  -delete <id>               Delete task by ID")
		fmt.Println("  -done <id>                 Mark task as done by ID")
		fmt.Println()
		fmt.Println("When listing tasks, [ ] means not completed and [X] means completed.")
	}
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
