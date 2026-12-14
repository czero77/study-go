package main

import "fmt"

func main() {
	var tasks []string = []string{"Learn Go", "Learn HTTP", "Learn API"}
	tasks = append(tasks, "Connect PostgreSQL")
	fmt.Println(len(tasks))
	tasks = append(tasks[0:1], tasks[2:]...)
	for i, task := range tasks {
		fmt.Printf("%d: %s\n", i, task)
	}
}
