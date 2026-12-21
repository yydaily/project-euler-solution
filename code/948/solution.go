package main

import (
	"fmt"
)

func solve(n int) int64 {
	dp := make([]int64, n+1)
	dp[0] = 1
	for length := 0; length < n-2; length++ {
		next := make([]int64, n+1)
		for h := 0; h <= length; h++ {
			next[h+1] += dp[h]
			if h > 0 {
				next[h-1] += dp[h]
			}
		}
		dp = next
	}
	var paths int64
	for _, x := range dp {
		paths += x
	}
	return (int64(1) << n) - 4*paths + dp[0]
}

func main() {
	fmt.Println(solve(60))
}
