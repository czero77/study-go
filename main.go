package main

import (
	"fmt"
	"gotest/users"
)

func main() {
	newUser := users.NewUser("Michael", 19)
	fmt.Println(newUser.Name, newUser.Age)
}
