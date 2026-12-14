package main

import (
	"fmt"
)

func getUserAge(age int) (string, error) {
	if age < 0 {
		return "", fmt.Errorf("age cannot be negative")
	} else if age < 18 {
		return "Minor", nil
	}
	return "Adult", nil
}

func main() {
	ages := [3]int{-5, 16, 25}
	for _, age := range ages {
		status, err := getUserAge(age)
		if err != nil {
			fmt.Println(err)
			continue
		}
		fmt.Println(status)
	}
}
