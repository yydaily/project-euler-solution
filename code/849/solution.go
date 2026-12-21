package main

import (
	"fmt"
)

func solve(n int) int32 {
	const mod = 1000000007
	mean := 2 * (n - 1)
	dp := make([][]int32, n+1)
	for k := range dp {
		dp[k] = make([]int32, n*mean+1)
	}
	dp[0][0] = 1
	for v := 0; v <= 2*mean; v++ {
		for k := 1; k <= n; k++ {
			low := max(2*k*(k-1), v+2*(k-1)*(k-2))
			high := min(k*v, k*mean, v+(k-1)*mean, n*mean-(n-k)*v)
			for s := low; s <= high; s++ {
				count := dp[k][s] + dp[k-1][s-v]
				if count >= mod {
					count -= mod
				}
				dp[k][s] = count
			}
		}
	}
	return dp[n][n*mean]
}

func main() {
	fmt.Println(solve(100))
}
