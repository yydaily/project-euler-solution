package main

import (
	"fmt"
)

func solve(n int64) int64 {
	const mod int64 = 1000000007
	var ans int64
	for k := int64(1); k*(k+1)/2 <= n; k++ {
		count := n - k*(k+1)/2 + 1
		q, r := count/k%mod, count%k
		triangle := q * (q + 1) / 2 % mod
		ans = (ans + k*triangle + r*(q+1)) % mod
	}
	return ans
}
func main() { fmt.Println(solve(10000000000000000)) }
