package main

import (
	"fmt"
)

func solve(n, coins int) int64 {
	const mod = 1000000000
	var count [5]int64
	for i := 0; i < 9; i++ {
		count[i/2] += int64(n / 9)
		if i < n%9 {
			count[i/2]++
		}
	}
	var dp [8]int64
	dp[0] = 1
	for i := 0; i < 2*coins; i++ {
		var next [8]int64
		for v := range next {
			for g, c := range count {
				next[v] = (next[v] + c*dp[v^g]) % mod
			}
		}
		dp = next
	}
	var total int64
	for _, x := range dp[1:] {
		total += x
	}
	return total % mod
}
func main() { fmt.Printf("%09d\n", solve(10000019, 100)) }
