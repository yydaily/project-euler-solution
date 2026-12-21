package main

import (
	"fmt"
)

const mod int64 = 1000000007

func inverse(x int64) int64 {
	result := int64(1)
	for e := mod - 2; e > 0; e /= 2 {
		if e%2 == 1 {
			result = result * x % mod
		}
		x = x * x % mod
	}
	return result
}

func solve(n int64) int64 {
	var top, bottom int64 = 1, 1
	for i := int64(1); i <= n; i++ {
		top = top * (n + i) % mod
		bottom = bottom * i % mod
	}
	equal := top * inverse(bottom*(n+1)%mod) % mod
	skew := equal * (3 * n) % mod * inverse(n+2) % mod
	return (equal*equal + skew*skew) % mod
}

func main() {
	fmt.Println(solve(100000000))
}
