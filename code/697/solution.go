package main

import (
	"fmt"
	"math"
)

func weights(n int, x float64) (float64, float64) {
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
	return left, right
}
func probability(n int, x float64) float64 {
	left, right := weights(n, x)
	return left / (left + right)
}
func solve(n int) float64 {
	x := float64(n)
	for i := 0; i < 12; i++ {
		left, right := weights(n, x)
		// The derivative is -1/(left+right).
		step := (3*left - right) / 4
		x += step
		if math.Abs(step) < 1e-9 {
			break
		}
	}
	return x / math.Log(10)
}
func main() { fmt.Printf("%.2f\n", solve(10000000)) }
