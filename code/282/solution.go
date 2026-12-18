package main

import "fmt"

const modulus int64 = 1475789056 // 14^8

func phi(n int64) int64 {
	result := n
	for _, p := range []int64{2, 3, 7} {
		if n%p == 0 {
			result -= result / p
		}
	}
	return result
}

func tower(height int, mod int64) int64 {
	if mod == 1 {
		return 0
	}
	if height <= 3 {
		return []int64{1, 2, 4, 16}[height] % mod
	}
	// Lift the exponent so that the power vanishes modulo the 2-part.
	period := phi(mod)
	exponent := tower(height-1, period) + period
	base, value := int64(2), int64(1)
	for exponent > 0 {
		if exponent%2 == 1 {
			value = value * base % mod
		}
		base = base * base % mod
		exponent /= 2
	}
	return value
}

func main() {
	height := 3
	for m := modulus; m > 1; m = phi(m) {
		height++
	}
	stable := tower(height, modulus)
	fmt.Println((1 + 3 + 7 + 61 + tower(7, modulus) + 2*stable - 9) % modulus)
}
