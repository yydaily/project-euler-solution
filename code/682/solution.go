package main

import (
	"fmt"
)

const mod int64 = 1000000007

func factor(d int) []int64 {
	p := make([]int64, d+1)
	p[0], p[d] = 1, mod-1
	return p
}
func multiply(a, b []int64) []int64 {
	c := make([]int64, len(a)+len(b)-1)
	for i, x := range a {
		for j, y := range b {
			c[i+j] = (c[i+j] + x*y) % mod
		}
	}
	return c
}
func parity(a []int64, bit int) []int64 {
	b := make([]int64, (len(a)+1-bit)/2)
	for i := bit; i < len(a); i += 2 {
		b[i/2] = a[i]
	}
	return b
}
func coefficient(p, q []int64, n int) int64 {
	for ; n > 0; n /= 2 {
		neg := append([]int64(nil), q...)
		for i := 1; i < len(q); i += 2 {
			neg[i] = mod - q[i]
		}
		p = parity(multiply(p, neg), n%2)
		q = parity(multiply(q, neg), 0)
	}
	return p[0]
}
func solve(n int) int64 {
	terms := [][4]int{{0, 0, 2, 1}, {1, 1, 3, -1}, {3, 5, 1, 1}}
	base := multiply(factor(1), multiply(factor(2), factor(3)))
	base = multiply(base, base)
	var ans int64
	for _, a := range terms {
		for _, b := range terms {
			index := n - a[1] - b[1]
			if index < 0 {
				continue
			}
			p := multiply(factor(a[2]), factor(b[2]))
			q := multiply(base, factor(4+a[0]+b[0]))
			ans += int64(a[3]*b[3]) * coefficient(p, q, index)
		}
	}
	return (ans%mod + mod) % mod
}
func main() { fmt.Println(solve(10000000)) }
