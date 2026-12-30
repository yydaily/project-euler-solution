package main

import (
	"fmt"
)

const mod = 1000000007

func triangle(x int64) int64 {
	x %= mod
	return x * (x + 1) / 2 % mod
}
func solve(n int64) int64 {
	n /= 2
	cutoff := min(n, 2000000)
	small := make([]int32, cutoff+1)
	for i := int64(1); i <= cutoff; i++ {
		small[i] = int32(i)
	}
	for p := int64(2); p <= cutoff; p++ {
		if small[p] == int32(p) {
			for i := p; i <= cutoff; i += p {
				small[i] -= small[i] / int32(p)
			}
		}
	}
	for i := int64(1); i <= cutoff; i++ {
		small[i] = (small[i] + small[i-1]) % mod
	}
	last := n / (cutoff + 1)
	large := make([]int64, last+1)
	prefix := func(q, index int64) int64 {
		if q <= cutoff {
			return int64(small[q])
		}
		return large[index]
	}
	for i := last; i >= 1; i-- {
		x := n / i
		value := triangle(x) - x
		// Both halves of the hyperbola use the same quotient x/d.
		d := int64(2)
		for ; d*d <= x; d++ {
			q := x / d
			phi := int64(small[d] - small[d-1])
			if phi < 0 {
				phi += mod
			}
			value -= prefix(q, i*d) + q*phi
		}
		value += (d - 1) * int64(small[d-1])
		large[i] = (value%mod + mod) % mod
	}
	var total int64
	for divisor := int64(1); divisor <= n; divisor *= 2 {
		total += prefix(n/divisor, divisor) - 1
	}
	return (total%mod + mod) % mod
}
func main() { fmt.Println(solve(1e11)) }
