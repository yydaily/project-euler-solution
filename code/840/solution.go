package main

import (
	"fmt"
)

func solve(n int) int64 {
	const mod = 999676999
	spf := make([]int, n+1)
	for p := 2; p*p <= n; p++ {
		if spf[p] != 0 {
			continue
		}
		for j := p * p; j <= n; j += p {
			if spf[j] == 0 {
				spf[j] = p
			}
		}
	}
	d, dp := make([]int64, n+1), make([]int64, n+1)
	dp[0] = 1
	for k := 1; k <= n; k++ {
		p := spf[k]
		d[k] = 1
		if p != 0 {
			d[k] = int64(k/p) + int64(p)*d[k/p]
		}
		// Increasing order permits repeated parts.
		for j := k; j <= n; j++ {
			dp[j] = (dp[j] + d[k]*dp[j-k]) % mod
		}
	}
	var total int64
	for _, v := range dp[1:] {
		total += v
	}
	return total % mod
}

func main() {
	fmt.Println(solve(50000))
}
