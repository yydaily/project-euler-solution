package main

import (
	"fmt"
	"math"
)

func solve(n int) float64 {
	var a, b, u, v int64 = 0, 1, 0, 1
	for i := 2; i <= n; i++ {
		a, b = b, b+a
		u, v = v, v+3*u
	}
	variance := float64(b - 1)
	return float64(v-3*b+2) / (variance * math.Sqrt(variance))
}

func main() {
	fmt.Printf("%.8f\n", solve(50))
}
