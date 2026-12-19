package main

import (
	"fmt"
	"strings"
)

func gcd(a, b int64) int64 {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}
func solve(n int) float64 {
	largest := make([]int, n+1)
	for p := 2; p <= n; p++ {
		if largest[p] == 0 {
			for j := p; j <= n; j += p {
				largest[j] = p
			}
		}
	}
	dp := make([]map[int64]float64, n+1)
	for i := range dp {
		dp[i] = make(map[int64]float64)
	}
	dp[0][1] = 1
	for p := n; p >= 2; p-- {
		if largest[p] != p {
			continue
		}
		for length := n / p * p; length >= p; length -= p {
			if largest[length] != p {
				continue
			}
			// Add all positive multiplicities of this cycle length.
			for used := n - length; used >= 0; used-- {
				for order, w := range dp[used] {
					next := order / gcd(order, int64(length)) * int64(length)
					for size := used + length; size <= n; size += length {
						w /= float64(size - used)
						dp[size][next] += w
					}
				}
			}
		}
		// Later lengths cannot increase the exponent of p.
		for i, row := range dp {
			reduced := make(map[int64]float64)
			for order, w := range row {
				for order%int64(p) == 0 {
					order /= int64(p)
					w *= float64(p * p)
				}
				reduced[order] += w
			}
			dp[i] = reduced
		}
	}
	value := 0.0
	for i := 0; i <= n; i++ {
		value = value/float64(n-i+1) + dp[i][1]
	}
	return value
}
func main() { fmt.Println(strings.ReplaceAll(fmt.Sprintf("%.9e", solve(350)), "e+", "e")) }
