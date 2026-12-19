package main

import "fmt"

func power(a, e, mod int64) int64 {
	r := int64(1)
	for ; e > 0; e >>= 1 {
		if e&1 != 0 {
			r = r * a % mod
		}
		a = a * a % mod
	}
	return r
}

func main() {
	const limit, mod = 100000000, 1000000009
	composite := make([]bool, limit+1)
	result := int64(1)
	for p := int64(2); p <= limit; p++ {
		if composite[p] {
			continue
		}
		for j := p * p; j <= limit; j += p {
			composite[j] = true
		}
		square := p * p % mod
		if p <= limit/2 {
			var exponent int64
			for q := limit / p; q > 0; q /= p {
				exponent += q
			}
			square = power(square, exponent, mod)
		}
		result = result * (1 + square) % mod
	}
	fmt.Println(result)
}
