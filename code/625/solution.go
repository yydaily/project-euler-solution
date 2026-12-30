package main

import (
	"fmt"
	"math"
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
		// Split d*j <= x at j = root. One division serves both sums.
		root := int64(math.Sqrt(float64(x)))
		for left := int64(1); left <= root; left++ {
			q := x / left
			phi := int64(small[left] - small[left-1])
			if phi < 0 {
				phi += mod
			}
			value -= phi * (q - root)
			if left > 1 {
				value -= prefix(q, i*left)
			}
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
