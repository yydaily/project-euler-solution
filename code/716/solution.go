package main

import (
	"fmt"
)

const mod int64 = 1000000007

func power(n int64) int64 {
	x, y := int64(2), int64(1)
	for ; n > 0; n >>= 1 {
		if n&1 != 0 {
			y = y * x % mod
		}
		x = x * x % mod
	}
	return y
}
func stats(n int64) (int64, int64, int64, int64) {
	x := power(n)
	return x - n - 1, x - 2*n, (n*x - 2*(x-1)) % mod, (n*(x+2) - 4*(x-1)) % mod
}
func solve(h, w int64) int64 {
	p, q, a, b := stats(h)
	u, v, c, d := stats(w)
	nodes := h * w * power(h+w) % mod
	covered := (2*a*c - b*d) % mod
	components := (2*p*u - q*v) % mod
	return (nodes - covered + components + 2*mod) % mod
}
func main() { fmt.Println(solve(10000, 20000)) }
