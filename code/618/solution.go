package main

import (
	"fmt"
)

func solve(last int) int64 {
	const mod = 1000000000
	fib := make([]int, last+1)
	fib[1] = 1
	for k := 2; k <= last; k++ {
		fib[k] = fib[k-1] + fib[k-2]
	}
	n := fib[last]
	composite := make([]bool, n+1)
	dp := make([]int64, n+1)
	dp[0] = 1
	for p := 2; p <= n; p++ {
		if composite[p] {
			continue
		}
		if p <= n/p {
			for j := p * p; j <= n; j += p {
				composite[j] = true
			}
		}
		// Above n-p only the requested sums can still matter.
		for j := p; j <= n-p; j++ {
			dp[j] = (dp[j] + int64(p)*dp[j-p]) % mod
		}
		for k := last; k >= 2 && fib[k] > n-p && fib[k] >= p; k-- {
			j := fib[k]
			dp[j] = (dp[j] + int64(p)*dp[j-p]) % mod
		}
	}
	var answer int64
	for _, v := range fib[2:] {
		answer += dp[v]
	}
	return answer % mod
}
func main() { fmt.Printf("%09d\n", solve(24)) }
