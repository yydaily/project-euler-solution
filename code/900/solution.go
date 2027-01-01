package main

import "fmt"

func solve(n int) int64 {
	const mod, inv21 int64 = 900497239, 471689030
	if n < 2 {
		return 0
	}
	x, base := int64(1), int64(2)
	for k := n / 2; k > 0; k >>= 1 {
		if k&1 != 0 {
			x = x * base % mod
		}
		base = base * base % mod
	}
	// y = 2^n and z = 8^floor(n/2).
	odd := int64(n % 2)
	square := x * x % mod
	y, z := square*(1+odd)%mod, square*x%mod
	scaled := 7*(y*y%mod-1) - 42*(y-1) + 9*(z-1) + 21*odd*z
	return (scaled%mod + mod) * inv21 % mod
}

func main() {
	fmt.Println(solve(10000))
}
