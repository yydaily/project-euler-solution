package main

import (
	"fmt"
	"math"
)

func expected(size int, p float64) float64 {
	q := 1 - p
	// Larger first groups cannot improve on splitting into smaller groups.
	bound := 1
	for bound < size && (float64(bound+1)+p/q)*math.Pow(q, float64(bound+1)) > 1 {
		bound++
	}
	clear, weighted, cost := make([]float64, bound+1), make([]float64, bound+1), make([]float64, size+1)
	for i := range clear {
		clear[i] = math.Pow(q, float64(i))
	}
	choices := []int{1}
	for n := 1; n <= size; n++ {
		if n > 1 && n <= bound {
			best := float64(n)
			for k := 1; k < n; k++ {
				next := weighted[k] + (1-clear[k])*cost[n-k] + clear[k]*weighted[n-k]
				best = min(best, next)
			}
			weighted[n] = 1 - clear[n] + best
		}
		cost[n] = float64(n)
		for _, k := range choices {
			cost[n] = min(cost[n], 1+weighted[k]+cost[n-k])
		}
		// Keep a whole group only if it beats every split into smaller groups.
		if n > 1 && n <= bound && 1+weighted[n] < cost[n] {
			cost[n] = 1 + weighted[n]
			choices = append(choices, n)
		}
	}
	return cost[size]
}
func main() {
	total := 0.0
	for i := 1; i <= 50; i++ {
		total += expected(10000, float64(i)/100)
	}
	fmt.Printf("%.6f\n", total)
}
