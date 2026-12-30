package main

import (
	"fmt"
	"slices"
)

const mod int64 = 100000007

func inverse(x int64) int64 {
	v := int64(1)
	for e := mod - 2; e > 0; e >>= 1 {
		if e&1 != 0 {
			v = v * x % mod
		}
		x = x * x % mod
	}
	return v
}
func solve() int64 {
	var fib [91]int64
	fib[1] = 1
	var indices []int64
	for i := 2; i <= 90; i++ {
		fib[i] = fib[i-1] + fib[i-2]
		for x := fib[i]; x > 0; x /= mod {
			d := x % mod
			if 2*d >= mod {
				break
			}
			indices = append(indices, d, min(2*d, mod-1-2*d))
		}
	}
	slices.Sort(indices)
	fact := make(map[int64]int64)
	pos, value := int64(0), int64(1)
	for _, end := range indices {
		for pos < end {
			pos++
			value = value * pos % mod
		}
		fact[end] = value
	}
	var total int64
	for _, f := range fib[2:] {
		central := int64(1)
		for x := f; x > 0; x /= mod {
			d := x % mod
			if 2*d >= mod {
				central = 0
				break
			}
			den := fact[d] * fact[d] % mod
			if 4*d < mod {
				central = central * fact[2*d] % mod * inverse(den) % mod
			} else {
				// Wilson: (2d)! * (mod-1-2d)! = -1 modulo mod.
				den = den * fact[mod-1-2*d] % mod
				central = central * (mod - inverse(den)) % mod
			}
		}
		n := f % mod
		total = (total + 8*central - 3*n*n - 2*n - 7) % mod
	}
	return (total + mod) % mod
}
func main() { fmt.Println(solve()) }
