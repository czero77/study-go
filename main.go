package main

import "fmt"

func main() {
	const maxUsers = 100
	currentUsers := 75
	availableSlots := maxUsers - currentUsers
	fmt.Println("Available slots:", availableSlots)
	if availableSlots == 0 {
		fmt.Println("Server is full")
	} else if availableSlots < 20 {
		fmt.Println("Server is almost full")
	} else {
		fmt.Println("Server has enough capacity")
	}
}
