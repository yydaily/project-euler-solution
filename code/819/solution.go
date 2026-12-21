package main

import (
	"fmt"
)

func solve(n int) float64 {
	prob, mean := make([]float64, n+1), make([]float64, n+1)
	prob[1] = 1
	for i := 2; i <= n; i++ {
		// Distinct parents after i independent draws from n positions.
		for j := i; j >= 1; j-- {
			prob[j] = (float64(j)*prob[j] + float64(n-j+1)*prob[j-1]) / float64(n)
		}
		cost := 1.0
		for j := 1; j < i; j++ {
			cost += prob[j] * mean[j]
		}
		mean[i] = cost / (1 - prob[i])
	}
	return mean[n]
}

func main() {
	fmt.Printf("%.6f\n", solve(1000))
}
