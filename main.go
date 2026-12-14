package main

import "fmt"

func main() {
	users := map[int]string{
		1: "Ivan",
		2: "Alex",
		3: "John",
	}
	users[4] = "Michael"
	users[2] = "Peter"
	delete(users, 3)
	val, exists := users[5]
	if exists {
		fmt.Println(val)
	} else {
		fmt.Println("Not found")
	}
	for ind, val := range users {
		fmt.Printf("%d: %s\n", ind, val)
	}
}
