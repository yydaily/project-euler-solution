package main

import (
	"fmt"
)

const mod int64 = 1000000007

func solve(n int) int64 {
	half := n / 2
	f, inv := make([]int32, n+1), make([]int32, half+1)
	composite := make([]bool, n+1)
	power, product := int64(1), int64(1)
	for i := 1; i <= n; i++ {
		power = power * 2 % mod
		f[i] = int32(power - 1)
		if i <= half {
			inv[i] = int32(product)
			product = product * int64(f[i]) % mod
		}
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
	for i := half; i >= 1; i-- {
		inv[i] = int32(int64(inv[i]) * back % mod)
		back = back * int64(f[i]) % mod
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
			f[j] = int32(int64(f[j]) * int64(inv[i]) % mod)
			if j <= half {
				inv[j] = int32(int64(inv[j]) * int64(f[i]) % mod)
			}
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
			f[i*p] = int32(int64(f[i*p]) * int64(f[i]) % mod)
		}
	}
	// Additive inversion isolates the least exponent.
	for p := 2; p <= n; p++ {
		if composite[p] {
			continue
		}
		for i := n / p; i >= 1; i-- {
			f[i*p] = (f[i*p] + int32(mod) - f[i]) % int32(mod)
		}
	}
	var total int64
	for _, x := range f {
		total += int64(x)
	}
	return total % mod
}

func main() {
	fmt.Println(solve(10000000))
}
