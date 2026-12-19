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
		value, decay := p, int64(1)
		for n := p; n <= limit; n++ {
			value = value * decay % mod
			if n%p == 0 {
				jump := power(p, n-1)
				for x := n; x%p == 0; x /= p {
					value = value * jump % mod
					decay = decay * inv % mod
				}
			}
			sums[n] = sums[n] * (value - 1) % mod * scale % mod
		}
	}
	var total int64
	for _, v := range sums[1:] {
		total += v
	}
	return total % mod
}
func main() { fmt.Println(solve(20000)) }
