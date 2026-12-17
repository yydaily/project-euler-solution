package main

import "fmt"

func main() {
	// L = 1 has zero base, so start the sum at L = 17.
	var previous, current int64 = 1, 17
	total := current
	for i := 2; i <= 12; i++ {
		previous, current = current, 18*current-previous
		total += current
	}
	fmt.Println(total)
}
