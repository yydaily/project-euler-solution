package main

import (
	"fmt"
)

func triangle(t int) uint64 {
	if t < 0 {
		return 0
	}
	return uint64((t + 1) * (t + 2) / 2)
}
func ways(t, a, b, c int) uint64 {
	return triangle(t) -
		triangle(t-a-1) - triangle(t-b-1) - triangle(t-c-1) +
		triangle(t-a-b-2) + triangle(t-b-c-2) + triangle(t-c-a-2) -
		triangle(t-a-b-c-3)
}

func solve(days int) uint64 {
	a, b := 1, 0
	for i := 1; i < days; i++ {
		a, b = 2*b, a+b
	}
	lines := uint64((a+1)*(b+1)*(b+1) - a*b*b)
	// Inclusion-exclusion modulo 2^64. The answer fits in 63 bits.
	var triples uint64
	for mask := 0; mask < 8; mask++ {
		x, y, z := mask&1, (mask>>1)&1, mask>>2
		for t := 0; t <= a+2*b-x-y-z; t++ {
			term := ways(t, a-x, b-y, b-z) * ways(t, b-x, a-y, b-z) * ways(t, b-x, b-y, a-z)
			if (x+y+z)%2 == 0 {
				triples += term
			} else {
				triples -= term
			}
		}
	}
	return 3*lines*lines - 2*triples
}

func main() {
	fmt.Println(solve(16))
}
