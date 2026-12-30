package main

import (
	"fmt"
)

const mod = 1000000007

func modPower(base, exponent int64) int64 {
	result := int64(1)
	for ; exponent > 0; exponent >>= 1 {
		if exponent&1 != 0 {
			result = result * base % mod
		}
		base = base * base % mod
	}
	return result
}

func coefficient(n, k int64) int64 {
	if k == 0 {
		return 0
	}
	total, falling, factorial := modPower(k, n), int64(1), int64(1)
	for j := int64(1); j < k; j++ {
		// Keep the partial sum multiplied by j!, clearing all denominators.
		falling = (mod - falling) * (n + 2 - j) % mod
		factorial = factorial * j % mod
		total = (total*j + falling*modPower(k-j, n)) % mod
	}
	return total * modPower(factorial, mod-2) % mod
}
func main() { fmt.Println(coefficient(10000000, 4000000)) }
