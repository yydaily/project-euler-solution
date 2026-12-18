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
	factor, ways := make([]int, bound+1), make([]int64, bound+1)
	ways[1] = 1
	total := (limit - g + 1) % mod
	for k := 2; k <= bound; k++ {
		if factor[k] == 0 {
			for j := k; j <= bound; j += k {
				factor[j] = k
			}
		}
		p, rest, e := factor[k], k/factor[k], 1
		for rest%p == 0 {
			rest /= p
			e++
		}
		ways[k] = ways[rest] * weight[e] % mod
		choices := (limit/int64(k) - g + 1) % mod
		total = (total + ways[k]*choices) % mod
	}
	return total
}
func main() { fmt.Println(solve(1000000, 1000000000000, 1000000000000000000)) }
