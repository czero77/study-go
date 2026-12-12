package main

import "fmt"

func main() {
	var sum int

	for i := 1; i < 100+1; i++ {
		if i%2 == 0 {
			continue
		}
		sum += i
	}
	fmt.Println("Summary:", sum)
}
