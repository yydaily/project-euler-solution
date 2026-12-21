package main

import (
	"fmt"
)

func solve(k int) float64 {
	n := k*(k-1)/2 + 1
	probability := 1.0
	for i := 2; i <= k; i++ {
		if i > 2 {
			probability *= float64(n)
		}
		for j := 0; j < i; j++ {
			probability /= float64(n - j)
		}
	}
	return probability
}

func main() {
	fmt.Printf("%.10e\n", solve(7))
}
