package main

import (
	"fmt"
	"math"
)

const mod = 1000000007

func inverse(base int64) int64 {
	result := int64(1)
	for e := int64(mod - 2); e > 0; e >>= 1 {
		if e&1 != 0 {
			result = result * base % mod
		}
		base = base * base % mod
	}
	return result
}

func solve(m, n int64) int64 {
	root := int64(math.Sqrt(float64(n)))
	low, high := make([]int64, root+1), make([]int64, root+1)
	for i := int64(1); i <= root; i++ {
		low[i] = i
		high[i] = n / i % mod
	}
	scale := int64(1)
	for p := int64(2); p <= m; p++ {
		d := int64(2)
		for d*d <= p && p%d != 0 {
			d++
		}
		if d*d <= p {
			continue
		}
		var e int64
		for x := m / p; x > 0; x /= p {
			e += x
		}
		scale = scale * ((e + 1) * (e + 2) / 2) % mod
		weight := e * inverse(e+2) % mod
		for i := int64(1); i <= root; i++ {
			j := i * p
			var v int64
			if j <= root {
				v = high[j]
			} else {
				v = low[n/j]
			}
			high[i] = (high[i] + mod - weight*v%mod) % mod
		}
		for x := root; x >= p; x-- {
			low[x] = (low[x] + mod - weight*low[x/p]%mod) % mod
		}
	}
	var total int64
	for i := int64(1); i <= root; i++ {
		extra := (low[i] - low[i-1]) * ((n/i - root) % mod)
		total = (total + high[i] + extra) % mod
	}
	return (total + mod) * scale % mod
}
func main() { fmt.Println(solve(200, 1000000000000)) }
