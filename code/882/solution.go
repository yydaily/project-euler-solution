package main

import (
	"fmt"
)

func weighted(x, v, unit, n int) int64 {
	total := int64(x) * int64(v)
	if x <= n/2 {
		// Append a zero or a one to the binary representation of x.
		total += weighted(2*x, max(v/2, v-unit), unit, n)
		if 2*x < n {
			total += weighted(2*x+1, v+unit, unit, n)
		}
	}
	return total
}

func solve(n int) int64 {
	if n == 0 {
		return 0
	}
	unit := 1
	for unit <= n {
		unit *= 2
	}
	total := weighted(1, unit, unit, n)
	return (total + int64(unit) - 1) / int64(unit)
}

func main() {
	fmt.Println(solve(100000))
}
