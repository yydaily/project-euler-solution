package main

import (
	"fmt"
)

func solve(x, y, z int) int64 {
	// Each direction may be the one with a fixed opposite-face pair.
	var layers int64 = (1 << x) + (1 << y) + (1 << z)
	pairings := 3*layers - 12
	var signs int64 = 1 << (x + y + z - 1)
	return pairings * signs
}

func main() {
	fmt.Println(solve(9, 10, 11))
}
