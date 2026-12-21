package main

import (
	"fmt"
)

func solve(n int) int64 {
	if n%2 != 0 {
		return 0
	}
	const mod int64 = 1000000007
	m := n / 2
	a, f, inv := make([]int64, m+1), make([]int64, m+1), make([]int64, m+1)
	a[0], f[0] = 1, 1
	var even, odd, scale int64 = 1, 0, 1
	for i := int64(1); i <= int64(m); i++ {
		inv[i] = 1
		if i > 1 {
			inv[i] = mod - mod/i*inv[mod%i]%mod
		}
		even = (2*i - 1) * (even + odd) % mod
		odd = 2 * i * (even + odd) % mod
		scale = scale * inv[i] % mod * ((mod + 1) / 2) % mod
		a[i] = even * scale % mod
		var sum int64
		for j := int64(1); j <= i; j++ {
			sum += a[j] * f[i-j]
			if j%8 == 0 {
				sum %= mod
			}
		}
		f[i] = ((even+odd)*scale%mod + mod - sum%mod) % mod
	}
	return f[m]
}
func main() { fmt.Println(solve(50000)) }
