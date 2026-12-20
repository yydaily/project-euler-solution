package main

import (
	"fmt"
)

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
func solve(n int) int {
	pos, start, tail := make([]int, n+1), make([]int, n+1), make([]int, n)
	value := 1
	for i := 1; i <= n; i++ {
		value = 3 * value % (n + 1)
		if value == 0 || pos[value] != 0 {
			panic("Card labels must be a permutation")
		}
		pos[value] = i
	}
	// Row i stores intervals [i, j] starting at index start[i].
	for i := 2; i <= n; i++ {
		start[i] = start[i-1] + n - i + 2
	}
	dp := make([]int, n*(n+1)/2)
	for j := 2; j <= n; j++ {
		for i := j - 1; i >= 1; i-- {
			tail[i] = dp[start[i+1]+j-i-1] + abs(pos[i]-pos[j])
			best := tail[i]
			for k := i + 1; k < j; k++ {
				best = min(best, dp[start[i]+k-i]+tail[k])
			}
			dp[start[i]+j-i] = best
		}
	}
	return dp[n-1]
}
func main() { fmt.Println(solve(976)) }
