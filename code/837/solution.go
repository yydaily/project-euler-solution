package main

import (
	"fmt"
)

const mod int64 = 1234567891

func inverse(x int64) int64 {
	y := int64(1)
	for e := mod - 2; e > 0; e /= 2 {
		if e%2 == 1 {
			y = y * x % mod
		}
		x = x * x % mod
	}
	return y
}

func solve(m, n int64) int64 {
	if (m+n)%2 != 0 {
		return 0
	}
	if m > n {
		m, n = n, m
	}
	half := (m + n) / 2
	var prev, curr, falling, factorial int64 = 0, 1, 1, 1
	for k := int64(0); k < m; k++ {
		// curr = k! [x^k] (1-x+x^2)^half.
		next := ((k-half)*curr + k*(2*half-k+1)%mod*prev) % mod
		prev, curr = curr, (next+mod)%mod
		falling = falling * (2*half - k) % mod
		factorial = factorial * (k + 1) % mod
	}
	return (falling + 2*curr) % mod * inverse(3*factorial%mod) % mod
}

func main() {
	fmt.Println(solve(123456789, 987654321))
}
