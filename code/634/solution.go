package main

import (
	"fmt"
	"math"
)

func root(n int64) int64 {
	x := int64(math.Sqrt(float64(n)))
	for x+1 <= n/(x+1) {
		x++
	}
	for x > 0 && x > n/x {
		x--
	}
	return x
}
func cube(n int64) int64 { return n * n * n }
func solve(n int64) int64 {
	bound := root(n)
	var total, limit int64
	for cube(limit+1) <= n/4 {
		limit++
	}
	mu := make([]int64, limit+1)
	for i := range mu {
		mu[i] = 1
	}
	composite := make([]bool, limit+1)
	for p := int64(2); p <= limit; p++ {
		if composite[p] {
			continue
		}
		if cube(p) <= bound {
			total--
		} // Exclude squares of prime cubes.
		for i := p; i <= limit; i += p {
			composite[i] = true
			mu[i] = -mu[i]
		}
		for i := p * p; i <= limit; i += p * p {
			mu[i] = 0
		}
	}
	for d := int64(2); d <= limit; d++ {
		if mu[d] == 0 {
			continue
		}
		c := cube(d)
		total += root(n/c) - 1
		total -= mu[d] * (bound / c)
	}
	return total
}
func main() { fmt.Println(solve(9e18)) }
