package main

import (
	"fmt"
)

func solve(n int) int32 {
	const mod = 1000000007
	mean := 2 * (n - 1)
	capD := n * n / 2
	dp := make([][]int32, n+1)
	for k := range dp {
		dp[k] = make([]int32, capD+1)
	}
	dp[0][0] = 1
	// Count the positive deficits on either side of the mean.
	for gap := mean; gap > 0; gap-- {
		for k := 1; k <= n-(gap+1)/2; k++ {
			high := min(2*k*(n-k), gap+2*(k-1)*(n-k+1))
			for d := k * gap; d <= high; d++ {
				count := dp[k][d] + dp[k-1][d-gap]
				if count >= mod {
					count -= mod
				}
				dp[k][d] = count
			}
		}
	}
	var answer int64
	for d := 0; d <= capD; d++ {
		var prefix int64
		for k := 0; k <= n; k++ {
			prefix = (prefix + int64(dp[k][d])) % mod
			answer = (answer + prefix*int64(dp[n-k][d])) % mod
		}
	}
	return int32(answer)
}

func main() {
	fmt.Println(solve(100))
}
