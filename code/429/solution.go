package main

import (
	"fmt"
	"math"
)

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

func contribution(p, limit, mod int64) int64 {
	square := p * p % mod
	if p <= limit/2 {
		var exponent int64
		for q := limit / p; q > 0; q /= p {
			exponent += q
		}
		square = power(square, exponent, mod)
	}
	return 1 + square
}

func main() {
	const limit, mod = 100000000, 1000000009
	result := contribution(2, limit, mod)
	root := int(math.Sqrt(limit))
	small := make([]bool, root+1)
	for p := 3; p*p <= root; p += 2 {
		if !small[p] {
			for j := p * p; j <= root; j += 2 * p {
				small[j] = true
			}
		}
	}
	block := max(32768, root)
	composite := make([]bool, block)
	for low := 3; low <= limit; low += 2 * block {
		high := min(limit, low+2*block-1)
		clear(composite)
		for p := 3; p*p <= high; p += 2 {
			if small[p] {
				continue
			}
			first := max(p*p, (low+p-1)/p*p)
			if first%2 == 0 {
				first += p
			}
			for j := first; j <= high; j += 2 * p {
				composite[(j-low)/2] = true
			}
		}
		for p := low; p <= high; p += 2 {
			if !composite[(p-low)/2] {
				result = result * contribution(int64(p), limit, mod) % mod
			}
		}
	}
	fmt.Println(result)
}
