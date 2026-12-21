package main

import (
	"fmt"
)

func solve(digits int) int64 {
	power, wins := int64(1), int64(0)
	for length := 1; length <= digits; length++ {
		losing := power - wins // Includes zero.
		if length%2 == 1 {
			wins += 9 * power
		} else {
			wins += 9 * losing
		}
		power *= 10
	}
	return wins
}

func main() {
	fmt.Println(solve(18))
}
