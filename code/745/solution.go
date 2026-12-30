package main

import (
	"fmt"
	"math"
)

func solve(n int64) int64 {
	const mod = 1000000007
	bound := int64(math.Sqrt(float64(n)))
	cut := min(bound, int64(math.Pow(float64(n), 0.4))+1)
	jordan := make([]int64, cut+1)
	for d := int64(1); d <= cut; d++ {
		jordan[d] = d * d
	}
	for p := int64(2); p <= cut; p++ {
		square := p * p
		if jordan[p] != square {
			continue
		}
		for j := p; j <= cut; j += p {
			jordan[j] -= jordan[j] / square
		}
	}
	var total int64
	for d := int64(1); d <= cut; d++ {
		total += jordan[d] * (n / (d * d)) % mod
		jordan[d] = (jordan[d-1] + jordan[d]) % mod
	}

	// For d > cut, collect all weights with t*d^2 <= n by prefix sums.
	size := n / ((cut + 1) * (cut + 1))
	large := make([]int64, size+1)
	for t := size; t >= 1; t-- {
		x := int64(math.Sqrt(float64(n / t)))
		value := x * (x + 1) % mod * (2*x + 1) % mod * 166666668 % mod
		for i := int64(2); i <= x; {
			q := x / i
			last := x / q
			var sub int64
			if q <= cut {
				sub = jordan[q]
			} else {
				sub = large[t*i*i]
			}
			value -= (last - i + 1) * sub
			i = last + 1
		}
		large[t] = (value%mod + mod) % mod
		total += large[t] - jordan[cut]
	}
	return (total%mod + mod) % mod
}
func main() { fmt.Println(solve(100_000_000_000_000)) }
