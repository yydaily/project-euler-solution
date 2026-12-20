package main

import (
	"fmt"
)

const mod int64 = 1000000007

func solve(n int64) int64 {
	var f0, d0, d1, d2 int64
	f1, d3 := int64(1), int64(1)
	for i := int64(1); i <= n; i++ {
		j := i - 1
		f := (j*f1 + j*j%mod*f0%mod*500000004) % mod * i % mod
		term := (j - 1) * (j - 2) / 2 % mod * d0 % mod
		d := j * ((2*d3 - (j-2)*d2%mod - term + 2*mod) % mod) % mod
		f0, f1 = f1, f
		d0, d1, d2, d3 = d1, d2, d3, d
	}
	odd, m := n%2, n/2
	h0, h1 := int64(0), int64(1)
	q0, q1, q2, mirror := int64(0), int64(0), int64(1), int64(1)
	for i := int64(1); i <= m; i++ {
		j := i - 1
		h := ((4*j+1+4*odd)*h1 + 4*j*j%mod*h0) % mod * i % mod
		q := ((2*j+1)*q2 - j*q1 + 2*j*(j-1)%mod*q0) % mod
		h0, h1 = h1, h
		q0, q1, q2 = q1, q2, (q+mod)%mod
		mirror = mirror * ((2*i - 1) * i % mod) % mod
	}
	extra := h1 + 2*q2 + 2*mirror
	if odd != 0 {
		extra = 2 * m * m % mod * h0
	}
	return (f1 + 2*d3 + extra) % mod * 125000001 % mod
}
func main() { fmt.Println((solve(823543) + solve(16777216)) % mod) }
