package main

import (
	"fmt"
)

func solve(n int) float64 {
	term, total := 1.0, 1.0
	for j := 1; j < n; j++ {
		term *= float64(n-j) / float64(n)
		total += term
		if float64(n)*term < 1e-12 {
			break
		}
	}
	return total
}
func main() { fmt.Printf("%.4f\n", solve(1000000)) }
