package main

import (
	"fmt"
)

func main() {
	score := 100
	scorePtr := &score
	if scorePtr != nil {
		fmt.Println(*scorePtr)
	}
	*scorePtr = 150
	fmt.Println(score)
}
