package main

import (
	"fmt"
)

func add(a, b int) int {
	return a + b
}

func isAdult(age int) bool {
	return age >= 18
}

func getUser(id int) (string, bool) {
	users := map[int]string{
		1: "Ivan",
		2: "Alex",
		3: "John",
	}
	name, exists := users[id]
	if exists {
		return name, true
	}
	return "", false
}

func main() {
	fmt.Println(add(1, 2))
	fmt.Println(isAdult(18))
	fmt.Println(getUser(1))
	fmt.Println(getUser(100))
}
