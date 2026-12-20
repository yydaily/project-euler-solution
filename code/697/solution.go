package main

import (
	"fmt"
	"math"
)

func probability(n int, x float64) float64 {
	left, right, weight := 1.0, 0.0, 1.0
	for k := n - 1; k > 0 && weight >= 1e-18; k-- {
		weight *= float64(k) / x
		left += weight
	}
	weight = 1
	for k := n; weight >= 1e-18; k++ {
		weight *= x / float64(k)
		right += weight
	}
	return left / (left + right)
}
func solve(n int) float64 {
	lo, hi := float64(n), float64(n)+2*math.Sqrt(float64(n))
	for i := 0; i < 50; i++ {
		mid := (lo + hi) / 2
		if probability(n, mid) > 0.25 {
			lo = mid
		} else {
			hi = mid
		}
	}
	return (lo + hi) / (2 * math.Log(10))
}
func main() { fmt.Printf("%.2f\n", solve(10000000)) }
