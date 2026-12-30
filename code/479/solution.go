package main

import "fmt"

const mod int64 = 1000000007

func power(a, n int64) int64 {
	result := int64(1)
	for n > 0 {
		if n&1 != 0 {
			result = result * a % mod
		}
		a = a * a % mod
		n >>= 1
	}
	return result
}

func solve(n int64) int64 {
	numerator, denominator := int64(0), int64(1)
	for k := int64(2); k <= n; k++ {
		square := k * k % mod
		a := (mod + 1 - square) % mod
		term := a * (mod + 1 - power(a, n)) % mod
		// Add term / square using a running common denominator.
		numerator = (numerator*square + denominator*term) % mod
		denominator = denominator * square % mod
	}
	return numerator * power(denominator, mod-2) % mod
}

func main() { fmt.Println(solve(1000000)) }
