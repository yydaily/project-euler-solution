package main

import (
	"fmt"
	"math"
	"sort"
)

func solve(limit int64) int64 {
	root := int64(math.Sqrt(float64(limit)))
	mu := make([]int64, root+1)
	composite := make([]bool, root+1)
	for i := range mu {
		mu[i] = 1
	}
	for p := int64(2); p <= root; p++ {
		if composite[p] {
			continue
		}
		for i := p; i <= root; i += p {
			mu[i] *= -1
			if i > p {
				composite[i] = true
			}
		}
		for i := p * p; i <= root; i += p * p {
			mu[i] = 0
		}
	}

	// Store the distinct floor quotients in increasing order.
	end := root + limit/(root+1) + 1
	x, dp := make([]int64, end), make([]int64, end)
	for i := int64(1); i < end; i++ {
		x[i] = i
		if i > root {
			x[i] = limit / (end - i)
		}
		for d := int64(1); d*d <= x[i]; d++ {
			if mu[d] != 0 {
				dp[i] += mu[d] * (x[i] / (d * d))
			}
		}
	}

	// Increasing x allows the smallest factor f to be used repeatedly.
	for f := root; f >= 2; f-- {
		if mu[f] == 0 {
			continue
		}
		start := sort.Search(len(x), func(i int) bool { return x[i] >= f*f })
		for i := start; i < len(x); i++ {
			y := x[i] / f
			j := y
			if y > root {
				j = end - limit/y
			}
			dp[i] += dp[j] - dp[f-1]
		}
	}
	return dp[end-1] - 1
}

func main() { fmt.Println(solve(10_000_000_000)) }
