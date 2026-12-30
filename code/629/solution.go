package main

import (
	"fmt"
)

const mod = 1000000007

func wins(n, k, width int) int64 {
	g := make([]int, n+1)
	seen := make([]int, width)
	for s := 1; s <= n; s++ {
		if k == 2 {
			g[s] = (s - 1) % 2
		} else if k >= 4 {
			g[s] = s - 1
		} else {
			// Enumerate each split into two or three heaps just once.
			for a := 1; a <= s/2; a++ {
				seen[g[a]^g[s-a]] = s
				for b := a; b <= (s-a)/2; b++ {
					seen[g[a]^g[b]^g[s-a-b]] = s
				}
			}
			for seen[g[s]] == s {
				g[s]++
			}
		}
	}
	dp := make([][]int64, n+1)
	for i := range dp {
		dp[i] = make([]int64, width)
	}
	dp[0][0] = 1
	active := 1
	for s := 1; s <= n; s++ {
		for active <= g[s] {
			active *= 2
		}
		for t := s; t <= n; t++ {
			limit := min(active, max(1, t-s))
			for v := 0; v < limit; v++ {
				dest := v ^ g[s]
				dp[t][dest] = (dp[t][dest] + dp[t-s][v]) % mod
			}
		}
	}
	var total int64
	for _, ways := range dp[n][1:] {
		total += ways
	}
	return total % mod
}
func solve(n int) int64 {
	width := 1
	for width < n {
		width *= 2
	}
	var total int64
	for k := 2; k <= min(n, 4); k++ {
		factor := 1
		if k == 4 {
			factor = n - 3
		}
		total += wins(n, k, width) * int64(factor)
	}
	return total % mod
}
func main() { fmt.Println(solve(200)) }
