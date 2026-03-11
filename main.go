package main

import (
	"log"

	"pwtech.ovh/todo-app/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		log.Fatal(err)
	}
}
