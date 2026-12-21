package main

import (
	"fmt"
)

func solve() int64 {
	var root, target int64 = 1, 1
	for i := 0; i < 17; i++ {
		root *= 10
		target *= 9
	}
	sum := root
	for d := root - target; d > 0; {
		d &= d - 1
		sum += target + d
	}
	return sum
}

func main() {
	fmt.Println(solve())
}
