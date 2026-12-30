package main

import (
	"fmt"
)

const mod = 1000000007

func power(a, e int64) int64 {
	result := int64(1)
	for ; e > 0; e /= 2 {
		if e%2 == 1 {
			result = result * a % mod
		}
		a = a * a % mod
	}
	return result
}
func solve(k, n int64) int64 {
	if k == 1 {
		return 1
	}
	exponent := (n + 1) % (mod - 1)
	// Factor out (-1)^(k+1), then scale the j-th partial sum by j! (j-1)!.
	total := (1 - k*((n+1)%mod)) % mod
	den, weight := int64(1), k*(k-1)%mod
	for j := int64(2); j < k; j++ {
		ratio := j * (j - 1) % mod
		total = (total*ratio + weight*(power(j, exponent)-1)) % mod
		den = den * ratio % mod
		weight = (mod - weight) * (k - j) % mod * (j - 1) % mod
	}
	if k%2 == 0 {
		total = -total
	}
	return (total + mod) * power(den, mod-2) % mod
}
func main() { fmt.Println(solve(10000000, 1e12)) }
