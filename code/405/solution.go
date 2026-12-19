package main

import "fmt"

func power(x, n, mod int64) int64 {
	result := int64(1)
	for ; n > 0; n >>= 1 {
		if n&1 != 0 {
			result = result * x % mod
		}
		x = x * x % mod
	}
	return result
}

func solve(k int64) int64 {
	mod := int64(1)
	for i := 0; i < 7; i++ {
		mod *= 17
	}
	phi := mod / 17 * 16
	n := power(10, k, phi)
	x := power(2, n, mod)
	numerator := (6*x*x - 20*x + 14) % mod
	return (numerator + mod) * power(15, phi-1, mod) % mod
}

func main() { fmt.Println(solve(1_000_000_000_000_000_000)) }
