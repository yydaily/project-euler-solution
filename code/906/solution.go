package main

import (
	"fmt"
)

func solve(n int) float64 {
	diagonal, total := 1.0, 1.0
	for s := 1; s < n; s++ {
		diagonal = (2*float64(n-s)*diagonal + 2*float64(n)) / float64(2*n-s)
		total += diagonal / float64(s+1)
	}
	return total / float64(n)
}

func main() {
	fmt.Printf("%.10f\n", solve(20000))
}
