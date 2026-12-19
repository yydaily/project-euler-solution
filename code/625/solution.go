package main

import (
	"fmt"
)

const mod = 998244353

func triangle(x int64) int64 {
	x %= mod
	return x * (x + 1) / 2 % mod
}
func solve(n int64) int64 {
	cutoff := min(n, 10000000)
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
		value := triangle(x)
		for left := int64(2); left <= x; {
			q := x / left
			right := x / q
			value -= ((right - left + 1) % mod) * prefix(q, i*left) % mod
			left = right + 1
		}
		large[i] = (value%mod + mod) % mod
	}
	var total int64
	for left := int64(1); left <= n; {
		q := n / left
		right := n / q
		total += (triangle(right) - triangle(left-1)) * prefix(q, left) % mod
		left = right + 1
	}
	return (total%mod + mod) % mod
}
func main() { fmt.Println(solve(1e11)) }
