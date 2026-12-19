package main

import (
	"fmt"
)

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}
func root(n int64, k int) int64 {
	lo, hi := int64(1), n+1
	for hi-lo > 1 {
		mid, v := (lo+hi)/2, int64(1)
		j := 0
		for ; j < k && v <= n/mid; j++ {
			v *= mid
		}
		if j == k {
			lo = mid
		} else {
			hi = mid
		}
	}
	return lo
}
func solve(n int64) int64 {
	const mod = 1000000000
	m := 0
	for x := n; x >= 2; x /= 2 {
		m++
	}
	count := make([]int64, m+1)
	for i := m; i >= 1; i-- {
		count[i] = root(n, i) - 1
		for j := 2 * i; j <= m; j += i {
			count[i] -= count[j]
		}
	}
	var total int64
	for i := 1; i <= m; i++ {
		for j := 1; j <= m; j++ {
			if gcd(i, j) != 1 {
				continue
			}
			pairs := (count[i] % mod) * (count[j] % mod)
			total += (pairs - count[max(i, j)] + 1) % mod
		}
	}
	return (total%mod + mod) % mod
}
func main() { fmt.Printf("%09d\n", solve(1e18)) }
