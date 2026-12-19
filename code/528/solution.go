package main

import (
	"fmt"
)

const mod int64 = 1000000007

func numerator(n, k, b, power, used int64) int64 {
	if used == k || power >= n {
		product := int64(1)
		for i := int64(1); i <= k; i++ {
			product = product * ((n + i) % mod) % mod
		}
		return product
	}
	return (numerator(n, k, b, power*b, used+1) - numerator(n-power-1, k, b, power*b, used+1)) % mod
}
func count(n, k, b int64) int64 {
	factorial, inverse := int64(1), int64(1)
	for i := int64(1); i <= k; i++ {
		factorial = factorial * i % mod
	}
	for e := mod - 2; e > 0; e >>= 1 {
		if e&1 != 0 {
			inverse = inverse * factorial % mod
		}
		factorial = factorial * factorial % mod
	}
	return (numerator(n, k, b, b, 0) + mod) * inverse % mod
}
func solve() int64 {
	total, n := int64(0), int64(1)
	for k := int64(1); k <= 15; k++ {
		n *= 10
		if k >= 10 {
			total += count(n, k, k)
		}
	}
	return total % mod
}
func main() { fmt.Println(solve()) }
