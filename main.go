package main

import "fmt"

func main() {
	var userIDs [5]int = [5]int{101, 102, 103, 104, 105}
	fmt.Println(len(userIDs))
	summ := 0
	for ind, val := range userIDs {
		fmt.Printf("%d: %d\n", ind, val)
		summ += val
	}
	fmt.Println(summ)

}
