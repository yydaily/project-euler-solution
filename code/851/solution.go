package main

import (
	"fmt"
)

const mod int64 = 1000000007

var coeff = [6][6]int64{
	{24185, -725550, 5804400, -17413200, 20895840, -8358336},
	{604625, -7255500, 26119800, -34826400, 14925600},
	{1692950, -10157700, 17413200, -8706600},
	{1209250, -3627750, 2418500},
	{266035, -319242},
	{15925}}

func power(x int64, e int) int64 {
	v := int64(1)
	for ; e > 0; e /= 2 {
		if e%2 == 1 {
			v = v * x % mod
		}
		x = x * x % mod
	}
	return v
}

func solve(n int) int64 {
	tau := make([]int64, n+1)
	factor := make([]int, n+1)
	tau[1] = 1
	for r := 1; r < n; r++ {
		k := r + 1
		if p := factor[k]; p != 0 {
			m := k / p
			value := tau[p] * tau[m]
			if m%p == 0 {
				value -= power(int64(p), 11) * tau[m/p]
			}
			tau[k] = (value%mod + mod) % mod
			continue
		}
		for j := k * k; j <= n; j += k {
			factor[j] = k
		}
		var total int64
		for j, t := 1, 1; t <= r; j, t = j+1, t+j+1 {
			term := int64((9*t-r)*(2*j+1)) * tau[r+1-t]
			if j%2 == 1 {
				total -= term
			} else {
				total += term
			}
		}
		tau[r+1] = (total%mod + mod) % mod * power(int64(r), 1000000005) % mod
	}
	sigma := []int64{1, 1, 1, 1, 1, 1}

	m, delta := int64(1), int64(1)
	for p := 2; p <= n; p++ {
		if factor[p] != 0 {
			continue
		}
		e := 0
		for q := n / p; q > 0; q /= p {
			e += q
		}
		m = m * power(int64(p), e) % mod
		for i := 0; i < 6; i++ {
			base, s := power(int64(p), 2*i+1), int64(1)
			for j := 0; j < e; j++ {
				s = (s*base + 1) % mod
			}
			sigma[i] = sigma[i] * s % mod
		}
		a, b, p11 := int64(0), int64(1), power(int64(p), 11)
		for j := 0; j < e; j++ {
			a, b = b, ((tau[p]*b-p11*a)%mod+mod)%mod
		}
		delta = delta * b % mod
	}
	total := -32 * delta
	for i := 0; i < 6; i++ {
		var v int64
		for j := 5 - i; j >= 0; j-- {
			v = (v*m + coeff[i][j]) % mod
		}
		total += sigma[i] * v % mod
	}
	return (total%mod + mod) % mod * power(501500160, 1000000005) % mod
}

func main() {
	fmt.Println(solve(10000))
}
