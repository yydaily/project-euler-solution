package main

import (
	"fmt"
)

const mod = 1000000007

func wins(n, k, width int) int64 {
	g := make([]int, n+1)
	reach := make([][][]bool, k+1)
	for p := 1; p <= k; p++ {
		reach[p] = make([][]bool, n+1)
		for i := range reach[p] {
			reach[p][i] = make([]bool, width)
		}
	}
	for s := 1; s <= n; s++ {
		for p := 2; p <= k; p++ {
			for a := 1; a < s; a++ {
				for v, ok := range reach[p-1][s-a] {
					if ok {
						reach[p][s][v^g[a]] = true
					}
				}
			}
		}
		for v := 0; v < width; v++ {
			found := false
			for p := 2; p <= k; p++ {
				if reach[p][s][v] {
					found = true
				}
			}
			if !found {
				g[s] = v
				break
			}
		}
		if k == 4 && g[s] != s-1 {
			panic("unexpected Grundy value")
		}
		reach[1][s][g[s]] = true
	}
	dp := make([][]int64, n+1)
	for i := range dp {
		dp[i] = make([]int64, width)
	}
	dp[0][0] = 1
	for s := 1; s <= n; s++ {
		for t := s; t <= n; t++ {
			for v := 0; v < width; v++ {
				dp[t][v] = (dp[t][v] + dp[t-s][v^g[s]]) % mod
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
