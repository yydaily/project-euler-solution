package main

import (
	"fmt"
	"math"
)

func solve(limit int) int64 {
	threshold := float64(limit) * math.Log(10)
	var total int64
	for p := 1; 2*p < limit; p++ {
		for k := 1; 2*p+k <= limit && (k-1)*(k-1) < 4*p; k++ {
			q := p + k
			// Rationalize 1 - (sqrt(q) - sqrt(p))^2 near the boundary.
			gap := float64(4*p-(k-1)*(k-1)) / (2*math.Sqrt(float64(p*q)) + float64(p+q-1))
			total += int64(math.Ceil(threshold / -math.Log1p(-gap)))
		}
	}
	return total
}

func main() { fmt.Println(solve(2011)) }
