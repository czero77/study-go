package main

import "fmt"

func main() {
	const (
		age        = 20
		hasAccount = true
		isBanned   = false
	)

	if age < 18 {
		fmt.Println("Access denied: too young")
	} else if !hasAccount {
		fmt.Println("Access denied: no account")
	} else if isBanned {
		fmt.Println("Access denied: banned")
	} else {
		fmt.Println("Welcome!")
	}
}
