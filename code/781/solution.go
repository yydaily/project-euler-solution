package main

import (
	"fmt"
)

func solve(n int) int64 {
	if n%2 != 0 {
		return 0
	}
	const mod int64 = 1000000007
	m := n / 2
	if m == 0 {
		return 1
	}
	f := make([]int64, m+1)
	f[1] = 1
	var previous int64
	for k := 1; k < m; k++ {
		var half int64
		for j := 1; j < (k+1)/2; j++ {
			half += f[j] * f[k-j]
			if j%8 == 0 {
				half %= mod
			}
		}
		square := 2 * (half % mod)
		if k%2 == 0 {
			square += f[k/2] * f[k/2]
		}
		f[k+1] = (int64(2*k+3)*f[k] + square + mod - previous) % mod
		previous = (f[k] + square) % mod
	}
	return f[m]
}
func main() { fmt.Println(solve(50000)) }
