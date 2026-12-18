package main

import "fmt"

func probability(q float64) float64 {
	dp := [21]float64{1}
	for x := 1; x <= 50; x++ {
		miss := float64(x) / q
		for hits := min(x, 20); hits > 0; hits-- {
			dp[hits] = dp[hits]*miss + dp[hits-1]*(1-miss)
		}
		dp[0] *= miss
	}
	return dp[20]
}

func main() {
	low, high := 50.0, 100.0
	for i := 0; i < 55; i++ {
		mid := (low + high) / 2
		if probability(mid) > 0.02 {
			low = mid
		} else {
			high = mid
		}
	}
	fmt.Printf("%.10f\n", (low+high)/2)
}
