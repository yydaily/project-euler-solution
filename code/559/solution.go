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
	f, d := make([]int64, n+1), make([]int64, n/2+1)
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
		full := n%k == 0
		end := m
		if full {
			end = (m + 1) / 2
		}
		for j := 1; j <= end; j++ {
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
		if full {
			// For k dividing n we only need [z^(m+1)] F(z) D_half(z)^2.
			for i := 0; i <= end; i++ {
				var v int64
				for j := 0; j < i; j++ {
					v += d[j] * f[n-(i+j)*k]
					if j%8 == 7 {
						v %= mod
					}
				}
				v = (2*(v%mod) + d[i]*f[n-2*i*k]) % mod
				value = (value + d[i]*v) % mod
			}
		} else {
			for i := 0; i <= m; i++ {
				value = (value + d[i]*f[n-i*k]) % mod
			}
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
