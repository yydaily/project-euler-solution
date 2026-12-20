package main

import (
	"fmt"
)

func inverse(x, m int64) int64 {
	a, b, u, v := m, x, int64(0), int64(1)
	for b != 0 {
		u, v = v, u-(a/b)*v
		a, b = b, a%b
	}
	return (u%m + m) % m
}
func solve(p int) int64 {
	const mod = 1000000007
	a, b, c := int64(1), int64(1), int64(1)
	for j := 0; j < p; j++ {
		a *= 17
		b *= 19
		c *= 23
	}
	step, offset := b*inverse(c, a)%a, a+b+c
	var k, best, twice int64
	for i := int64(0); i < a; i++ {
		// Either use only c or extend the previous minimum by b.
		best = min(best, c*k)
		first := offset + best
		count, residue := first/a, first%a
		twice = (twice + count*((first-a+residue)%mod)) % mod
		k = (k + step) % a
		best += b
	}
	return twice * ((mod + 1) / 2) % mod
}
func main() { fmt.Println(solve(6)) }
