package main

import "fmt"

func main() {
	const appName string = "Go Learning"
	const maxUsers int = 100
	var currentUsers int = 25

	fmt.Println("App Name:", appName)
	fmt.Println("Max Users:", maxUsers)
	fmt.Println("Current Users:", currentUsers)
	fmt.Println("Remaining User slots:", maxUsers-currentUsers)
}
