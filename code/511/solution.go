package main

import (
	"fmt"
)

const mod int64 = 1000000000

func product(a, b []int64) []int64 {
	k := len(a)
	raw := make([]int64, 2*k)
	if k <= 96 {
		// In each batch, a cell receives at most eight products.
		for i, v := range a {
			if v != 0 {
				for j, u := range b {
					raw[i+j] += u * v
				}
			}
			if i%8 == 7 || i == k-1 {
				for j := range raw {
					raw[j] %= mod
				}
			}
		}
		return raw
	}

	m := (k + 1) / 2
	x, y := make([]int64, m), make([]int64, m)
	copy(x, a[:m])
	copy(y, b[:m])
	for i := 0; i < k-m; i++ {
		x[i] = (x[i] + a[i+m]) % mod
		y[i] = (y[i] + b[i+m]) % mod
	}
	lo := product(a[:m], b[:m])
	hi := product(a[m:], b[m:])
	mid := product(x, y)
	copy(raw, lo)
	copy(raw[2*m:], hi)
	for i, v := range mid {
		cross := v - lo[i]
		if i < len(hi) {
			cross -= hi[i]
		}
		raw[i+m] = (raw[i+m] + cross + 2*mod) % mod
	}
	return raw
}

func multiply(a, b []int64) []int64 {
	k := len(a)
	raw := product(a, b)
	for i := 0; i < k; i++ {
		raw[i] = (raw[i] + raw[i+k]) % mod
	}
	return raw[:k]
}
func solve(n, k int64) int64 {
	base, result := make([]int64, k), make([]int64, k)
	for d := int64(1); d*d <= n; d++ {
		if n%d != 0 {
			continue
		}
		base[d%k]++
		if d*d != n {
			base[n/d%k]++
		}
	}
	result[0] = 1
	for e := n; e > 0; e >>= 1 {
		if e&1 != 0 {
			result = multiply(result, base)
		}
		if e > 1 {
			base = multiply(base, base)
		}
	}
	return result[(k-n%k)%k]
}
func main() { fmt.Printf("%09d\n", solve(1234567898765, 4321)) }
