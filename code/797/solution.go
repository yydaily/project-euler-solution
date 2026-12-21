package main

import (
	"fmt"
)

const mod int64 = 1000000007

func solve(n int) int64 {
	f, inv := make([]int64, n+1), make([]int64, n+1)
	composite := make([]bool, n+1)
	power, product := int64(1), int64(1)
	for i := 1; i <= n; i++ {
		power = power * 2 % mod
		f[i] = power - 1
		inv[i] = product
		product = product * f[i] % mod
	}
	if product == 0 {
		panic("Non-invertible value")
	}
	back := int64(1)
	for e := mod - 2; e > 0; e /= 2 {
		if e%2 == 1 {
			back = back * product % mod
		}
		product = product * product % mod
	}
	for i := n; i >= 1; i-- {
		inv[i] = inv[i] * back % mod
		back = back * f[i] % mod
	}
	// Multiplicative inversion yields Phi_i(2).
	for p := 2; p <= n; p++ {
		if composite[p] {
			continue
		}
		for i := n / p; i >= 1; i-- {
			j := i * p
			if i > 1 {
				composite[j] = true
			}
			f[j] = f[j] * inv[i] % mod
			inv[j] = inv[j] * f[i] % mod
		}
	}
	for i := 1; i <= n; i++ {
		f[i]++
	}
	for p := 2; p <= n; p++ {
		if composite[p] {
			continue
		}
		for i := 1; i <= n/p; i++ {
			f[i*p] = f[i*p] * f[i] % mod
		}
	}
	// Additive inversion isolates the least exponent.
	for p := 2; p <= n; p++ {
		if composite[p] {
			continue
		}
		for i := n / p; i >= 1; i-- {
			f[i*p] = (f[i*p] + mod - f[i]) % mod
		}
	}
	var total int64
	for _, x := range f {
		total += x
	}
	return total % mod
}

func main() {
	fmt.Println(solve(10000000))
}
