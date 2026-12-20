package main

import (
	"fmt"
)

func solve(limit int) int64 {
	const mod = 1000000007
	size := 4 * limit
	fact, inv := make([]int64, size+1), make([]int64, size+1)
	fact[0] = 1
	for i := 1; i <= size; i++ {
		fact[i] = fact[i-1] * int64(i) % mod
	}
	base := fact[size]
	inv[size] = 1
	for e := mod - 2; e > 0; e >>= 1 {
		if e&1 != 0 {
			inv[size] = inv[size] * base % mod
		}
		base = base * base % mod
	}
	for i := size; i > 0; i-- {
		inv[i-1] = inv[i] * int64(i) % mod
	}
	a, b := make([]int64, limit+1), make([]int64, limit+1)
	power := int64(1)
	for j := 0; j <= limit; j++ {
		a[j] = power * inv[j] % mod
		b[j] = fact[2*j] * fact[2*j] % mod * inv[4*j] % mod * inv[j] % mod
		power = power * (mod - 4) % mod
	}
	var total int64
	for n := 2; n <= limit; n++ {
		var row int64
		for j := 0; j <= n; j++ {
			row += a[n-j] * b[j] % mod * fact[n+3*j-1] % mod
		}
		total = (total + int64(8*n)*fact[n]%mod*(row%mod)) % mod
	}
	return total
}
func main() { fmt.Println(solve(2021)) }
