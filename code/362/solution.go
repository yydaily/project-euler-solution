package main

import (
	"fmt"
	"math"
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

	high := limit / (root + 1)
	end := root + high + 1
	dp := make([]int64, end)
	// Small x use a prefix count. Index end-i represents floor(limit/i).
	for x := int64(1); x <= root; x++ {
		dp[x] = dp[x-1]
		if mu[x] != 0 {
			dp[x]++
		}
	}
	for d := int64(1); d <= root; d++ {
		if mu[d] == 0 {
			continue
		}
		bound := limit / (d * d)
		for i := int64(1); i <= high && i <= bound; i++ {
			dp[end-i] += mu[d] * (bound / i)
		}
	}

	// Increasing x allows the smallest factor f to be used repeatedly.
	for f := root; f >= 2; f-- {
		if mu[f] == 0 {
			continue
		}
		square, skip := f*f, dp[f-1]
		for x := square; x <= root; x++ {
			dp[x] += dp[x/f] - skip
		}
		bound, split := limit/f, high/f
		for i := min(high, limit/square); i >= 1; i-- {
			var j int64
			if i <= split {
				j = end - i*f
			} else {
				j = bound / i
			}
			dp[end-i] += dp[j] - skip
		}
	}
	return dp[end-1] - 1
}

func main() { fmt.Println(solve(10_000_000_000)) }
