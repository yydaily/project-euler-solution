package main

import (
	"fmt"
	"math/bits"
)

const mod = 101 * 101 * 101 * 101

func power(base, n int64) int64 {
	result := int64(1)
	for ; n > 0; n /= 2 {
		if n%2 == 1 {
			result = result * base % mod
		}
		base = base * base % mod
	}
	return result
}
func solve(g, limit, n int64) int64 {
	bound := int(limit / g)
	size := bits.Len(uint(bound))
	powers, weight := make([]int64, size+1), make([]int64, size)
	for e := range powers {
		powers[e] = power(int64(e), n)
	}
	for e := 1; e < size; e++ {
		weight[e] = (powers[e+1] - 2*powers[e] + powers[e-1] + 2*mod) % mod
	}
	// Earlier entries hold weights, later entries hold a prime divisor or zero.
	table := make([]int32, bound+1)
	table[1] = 1
	total := (limit - g + 1) % mod
	for k := 2; k <= bound; k++ {
		p := int(table[k])
		if p == 0 {
			p = k
			if p <= bound/p {
				for j := p * p; j <= bound; j += p {
					table[j] = int32(p)
				}
			}
		}
		rest, e := k/p, 1
		for rest%p == 0 {
			rest /= p
			e++
		}
		table[k] = int32(int64(table[rest]) * weight[e] % mod)
		choices := (limit/int64(k) - g + 1) % mod
		total = (total + int64(table[k])*choices) % mod
	}
	return total
}
func main() { fmt.Println(solve(1000000, 1000000000000, 1000000000000000000)) }
