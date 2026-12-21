package main

import (
	"fmt"
	"math"
)

func rolls(n int) float64 {
	cost, next := make([]float64, n), make([]float64, n)
	for t := 0; t < 32; t++ {
		for x := 1; x < n; x++ {
			next[x] = float64(x) + math.Min(cost[5*x%n]/5, cost[6*x%n]/6)
		}
		cost, next = next, cost
	}
	return cost[1]
}

func solve(limit int) string {
	total := 0.0
	for n := 2; n <= limit; n++ {
		total += rolls(n)
	}
	return fmt.Sprintf("%.6f", total)
}

func main() {
	fmt.Println(solve(1000))
}
