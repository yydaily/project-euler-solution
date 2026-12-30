package main

import (
	"fmt"
)

const mod int64 = 1000000007

func conv(a, b []int64, n, step int) int64 {
	var result int64
	for i := 1; i <= n/step; i++ {
		result = (result + a[i]*b[n-i*step]) % mod
	}
	return result
}
func pairCount(f []int64, n int) int64 {
	var result int64
	for i := 1; 2*i < n; i++ {
		result = (result + f[i]*f[n-i]) % mod
	}
	if n%2 == 0 {
		half := f[n/2]
		result = (result + half*(half+1)/2) % mod
	}
	return result
}
func tripleCount(f, pairs []int64, n int) int64 {
	three := conv(f, pairs, n, 1) + conv(f, f, n, 2)
	if n%3 == 0 {
		three += f[n/3]
	}
	return three * 333333336 % mod
}
func extend(f, pairs []int64, n int) int64 {
	pairs[n] = pairCount(f, n)
	return tripleCount(f, pairs, n)
}
func solve(n int) int64 {
	a, c, y := make([]int64, n+1), make([]int64, n+1), make([]int64, n+1)
	a2, c2, a3 := make([]int64, n+1), make([]int64, n+1), make([]int64, n+1)
	for m := 0; m < n; m++ {
		var empty int64
		if m == 0 {
			empty = 1
		}
		a3[m] = extend(a, a2, m)
		c2[m] = pairCount(c, m)
		c[m+1] = (2*(empty+a[m]+a2[m]) + a3[m]) % mod
		y[m+1] = (empty + c[m] + c2[m]) % mod
		a[m+1] = (c[m+1] + y[m+1]) % mod
	}
	m := n - 1
	c3 := tripleCount(c, c2, m)
	a4 := conv(a, a3, m, 1) + conv(a, a2, m, 2) + conv(a, a, m, 3)
	if m%4 == 0 {
		a4 += a[m/4]
	}
	vertices := a[n] + a4*250000002%mod + a3[m] + c3
	directed := conv(a, a, n, 1) - conv(y, y, n, 1)
	var fixed int64
	if n%2 == 0 {
		fixed = c[n/2]
	}
	return ((vertices-(directed-fixed)*500000004)%mod + mod) % mod
}
func main() { fmt.Println(solve(10000)) }
