package main

import (
	"fmt"
)

func solve() int64 {
	n := int64(1)
	for i := 0; i < 17; i++ {
		n *= 7
	}
	var sum, bit, j int64 = 0, 1, 0
	for m := n + 1; m > 0; m >>= 1 {
		if m&1 != 0 {
			sum += j * bit
		}
		bit *= 2
		j++
	}
	return sum - (j - 1)
}

func main() {
	fmt.Println(solve())
}
