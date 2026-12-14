package main

import (
	"fmt"
)

type Task struct {
	ID          int
	Title       string
	Description string
	IsCompleted bool
}

func main() {
	task1 := Task{
		ID:          1,
		Title:       "Learn Go Structs",
		Description: "Understanding structures in Go",
		IsCompleted: false,
	}
	fmt.Println(task1.ID, task1.Title, task1.Description, task1.IsCompleted)
	task1.IsCompleted = true
	fmt.Println(task1.ID, task1.Title, task1.Description, task1.IsCompleted)
}
