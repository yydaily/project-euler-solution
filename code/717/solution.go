package main

import (
	"fmt"
)

func power(exponent, mod int64) int64 {
	x, result := int64(2), int64(1)
	for ; exponent > 0; exponent >>= 1 {
		if exponent&1 != 0 {
			result = result * x % mod
		}
		x = x * x % mod
	}
	return result
}

// Two base-p digits of 2^(p-1) modulo p^2.
func quotient(p int64) int64 {
	lo, hi, bit := int64(1), int64(0), int64(1)
	for bit <= (p-1)/2 {
		bit *= 2
	}
	for ; bit > 0; bit >>= 1 {
		factor := int64(1)
		if (p-1)&bit != 0 {
			factor = 2
		}
		product := factor * lo * lo
		hi = (2*factor*lo*hi + product/p) % p
		lo = product % p
	}
	return hi
}
func solve(limit int64) int64 {
	composite := make([]bool, limit)
	var total int64
	for p := int64(3); p < limit; p += 2 {
		if composite[p] {
			continue
		}
		for j := p * p; j < limit; j += 2 * p {
			composite[j] = true
		}
		a := power(power(p, p-1), p)
		total += (a*quotient(p) + (a & 1)) % p
	}
	return total
}
func main() { fmt.Println(solve(10_000_000)) }
