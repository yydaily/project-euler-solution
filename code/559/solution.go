package main

import (
	"fmt"
)

const mod int64 = 1000000123

func power(x, e int64) int64 {
	v := int64(1)
	for ; e > 0; e >>= 1 {
		if e&1 != 0 {
			v = v * x % mod
		}
		x = x * x % mod
	}
	return v
}
func solve(n, rows, first, last int) int64 {
	f, d := make([]int64, n+1), make([]int64, n+1)
	f[0], d[0] = 1, 1
	for i := 1; i <= n; i++ {
		f[i] = f[i-1] * int64(i) % mod
	}
	factor, inv := power(f[n], int64(rows)), power(f[n], mod-2)
	for i := n; i > 0; i-- {
		f[i] = power(inv, int64(rows))
		inv = inv * int64(i) % mod
	}
	var total int64
	for k := first; k <= last; k++ {
		m := (n - 1) / k
		for j := 1; j <= m; j++ {
			var v int64
			for i := 1; i <= j; i++ {
				v += d[j-i] * f[k*i]
				if i%8 == 0 {
					v %= mod
				}
			}
			d[j] = (mod - v%mod) % mod
		}
		var value int64
		for i := 0; i <= m; i++ {
			value = (value + d[i]*f[n-i*k]) % mod
		}
		if m%2 == 0 {
			total += value
		} else {
			total -= value
		}
	}
	return (total%mod + mod) % mod * factor % mod
}
func main() { fmt.Println(solve(50000, 50000, 1, 50000)) }
