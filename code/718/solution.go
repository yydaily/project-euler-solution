package main

import (
	"fmt"
	"slices"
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
	step, jump := b*inverse(c, a)%a, c*inverse(b, a)%a
	starts := []int64{0}
	for k := int64(1); ; k++ {
		i := k * jump % a
		if i*b < k*c {
			break
		}
		starts = append(starts, i)
	}
	slices.Sort(starts)
	starts = append(starts, a)

	// Sum 12*a*G over arithmetic runs of first reachable values.
	total := a * (a - 1) % mod * (a + 1) % mod
	for j, left := range starts[:len(starts)-1] {
		m := starts[j+1] - left
		first := a + b + c + left*step%a*c
		u := m * (m - 1) % mod * b % mod
		total = (total + 6*m%mod*(first%mod)%mod*((first-a)%mod) +
			3*u%mod*((2*first-a)%mod) + u*(2*m-1)%mod*b) % mod
	}
	return total * inverse(12*a, mod) % mod
}
func main() { fmt.Println(solve(6)) }
