package main

import "fmt"

func power(a, e, mod int64) int64 {
	r := int64(1)
	for ; e > 0; e >>= 1 {
		if e&1 != 0 {
			r = r * a % mod
		}
		a = a * a % mod
	}
	return r
}

func fib(k, m int64) (int64, int64) {
	if k == 0 {
		return 0, 1
	}
	a, b := fib(k/2, m)
	c := a * (2*b - a + m) % m
	d := (a*a + b*b) % m
	if k%2 == 0 {
		return c, d
	}
	return d, (c + d) % m
}

func main() {
	const mod int64 = 1000000007
	n := int64(1)
	for i := 0; i < 14; i++ {
		n *= 11
	}
	u, v := fib(n-2, mod-1)
	a, b := power(3, v, mod), power(2, 2*u+v, mod)
	aa, bb, ab := a*a%mod, b*b%mod, a*b%mod
	x := (4*aa + 3*bb + ab) % mod * power(12, mod-2, mod) % mod
	y := 4*bb - 3*aa + ab
	fmt.Println((x + y + 3*mod) % mod)
}
