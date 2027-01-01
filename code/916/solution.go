package main

import (
	"fmt"
)

const mod int64 = 1000000007

func power(x, e int64) int64 {
	result := int64(1)
	for ; e > 0; e /= 2 {
		if e%2 == 1 {
			result = result * x % mod
		}
		x = x * x % mod
	}
	return result
}

func inverse(x int64) int64 { return power(x, mod-2) }

func solve(n int64) int64 {
	var top, bottom int64 = power(2, (n+1)/2), 1
	for i := int64(1); i <= n/2; i++ {
		top = top * (2*n + 1 - 2*i) % mod
		bottom = bottom * i % mod
	}
	equal := top * inverse(bottom*(n+1)%mod) % mod
	skew := equal * (3 * n) % mod * inverse(n+2) % mod
	return (equal*equal + skew*skew) % mod
}

func main() {
	fmt.Println(solve(100000000))
}
