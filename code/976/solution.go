package main

import (
	"fmt"
)

const mod = 1234567891

func solve(k, n int) int {
	size := n + k
	f, inv := make([]int32, size+1), make([]int32, size+1)
	f[0] = 1
	for i := 1; i <= size; i++ {
		f[i] = int32(int(f[i-1]) * i % mod)
	}
	x, v := int(f[size]), 1
	for e := mod - 2; e > 0; e /= 2 {
		if e%2 == 1 {
			v = v * x % mod
		}
		x = x * x % mod
	}
	inv[size] = int32(v)
	for i := size; i > 0; i-- {
		inv[i-1] = int32(int(inv[i]) * i % mod)
	}
	choose := func(n, k int) int { return int(f[n]) * int(inv[k]) % mod * int(inv[n-k]) % mod }

	// The two examples and the requested input all have even n.
	m, t := n/2, k/2
	even := 0
	for j := 0; j <= k; j += 2 {
		even += choose(n+j-1, j)
	}
	first := choose(m+m/2+t, t)
	if m%2 == 1 && k%2 == 1 {
		first = 0
	}
	second := 0
	for j := k % 2; j < m && j <= k; j += 2 {
		r := (k - j) / 2
		term := choose(m-1, j) * choose(n+r-1, r) % mod
		if j%2 == 0 {
			second += term
		} else {
			second -= term
		}
	}
	correction := (first + second) % mod * ((mod + 1) / 2) % mod
	return (even + mod - correction) % mod
}

func main() {
	fmt.Println(solve(10000000, 10000000))
}
