package main

import (
	"fmt"
)

const mod int64 = 1000000007

var fac, inv, two []int64

func coeff(a, b, c int) int64 {
	if a < 0 || b < 0 || c < 0 || a%2 != b%2 || b%2 != c%2 {
		return 0
	}
	var sum int64
	for k := a % 2; k <= a && k <= b && k <= c; k += 2 {
		x, y, z := (a-k)/2, (b-k)/2, (c-k)/2
		v := fac[x+y+z+k] * two[k] % mod * inv[k] % mod
		sum += v * inv[x] % mod * inv[y] % mod * inv[z] % mod
	}
	return sum % mod
}

func count(bits, a, b, c int) int64 {
	if bits == 0 {
		return coeff(a, b, c) + coeff(a-1, b, c) + coeff(a, b, c-1) + coeff(a-1, b-1, c) + coeff(a, b-1, c-1) - coeff(a, b-2, c)
	}
	t := bits & -bits
	bits -= t
	return (count(bits, a, b+t, c+t) + count(bits, a+t, b, c+t) + count(bits, a+t, b+t, c)) % mod
}

func solve(n int) int64 {
	if n%2 != 0 {
		return 0
	}
	fac, inv, two = make([]int64, n+1), make([]int64, n+1), make([]int64, n+1)
	fac[0], two[0] = 1, 1
	for i := 1; i <= n; i++ {
		fac[i] = fac[i-1] * int64(i) % mod
		two[i] = two[i-1] * 2 % mod
	}
	base := fac[n]
	inv[n] = 1
	for e := mod - 2; e > 0; e /= 2 {
		if e%2 == 1 {
			inv[n] = inv[n] * base % mod
		}
		base = base * base % mod
	}
	for i := n; i > 0; i-- {
		inv[i-1] = inv[i] * int64(i) % mod
	}
	num := (count(n/2, 0, 0, 0) + mod) % mod
	return num * (two[n] - 1) % mod * ((mod + 1) / 2) % mod
}

func main() {
	fmt.Println(solve(100000))
}
