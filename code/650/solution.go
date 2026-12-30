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
func solve(limit int64) int64 {
	composite := make([]bool, limit+1)
	sums := make([]int64, limit+1)
	for i := range sums {
		sums[i] = 1
	}
	for p := int64(2); p <= limit; p++ {
		if composite[p] {
			continue
		}
		for j := p * p; j <= limit; j += p {
			composite[j] = true
		}
		inv, scale := power(p, mod-2), power(p-1, mod-2)
		value, decay := p*scale%mod, int64(1)
		jump := power(p, p-1)
		step := jump * p % mod
		for m := p; m <= limit; m += p {
			for x := m; x%p == 0; x /= p {
				value = value * jump % mod
				decay = decay * inv % mod
			}
			// No other multiple of p occurs before m+p.
			end := min(m+p, limit+1)
			for n := m; n < end; n++ {
				sums[n] = sums[n] * (value + mod - scale) % mod
				value = value * decay % mod
			}
			jump = jump * step % mod
		}
	}
	var total int64
	for _, v := range sums[1:] {
		total += v
	}
	return total % mod
}
func main() { fmt.Println(solve(20000)) }
