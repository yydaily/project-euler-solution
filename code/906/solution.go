package main

import (
	"fmt"
)

func solve(n int) float64 {
	total := 0.0
	for a := 0; a < n; a++ {
		disjoint, row := 1.0, 0.0
		for b := 0; b < n-a; b++ {
			row += disjoint / float64(a+b+1)
			if disjoint < 1e-22 || b+1 == n-a {
				break
			}
			disjoint *= float64(n-1-a-b) / float64(n-1-b)
		}
		total += row
	}
	return total / float64(n)
}

func main() {
	fmt.Printf("%.10f\n", solve(20000))
}
