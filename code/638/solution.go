package main

import (
	"fmt"
)

const mod = 1000000007

func power(a, e int64) int64 {
	r := int64(1)
	for ; e > 0; e /= 2 {
		if e%2 == 1 {
			r = r * a % mod
		}
		a = a * a % mod
	}
	return r
}
func paths(a, b, k int64) int64 {
	num, den, lo, hi := int64(1), int64(1), int64(1), power(k, a)
	for i := int64(1); i <= b; i++ {
		if k == 1 {
			num = num * (a + i) % mod
			den = den * i % mod
		} else {
			lo = lo * k % mod
			hi = hi * k % mod
			num = num * (hi - 1) % mod
			den = den * (lo - 1) % mod
		}
	}
	if den == 0 {
		panic("zero denominator")
	}
	return num * power(den, mod-2) % mod
}
func solve() int64 {
	var total int64
	for k, x := int64(1), int64(10); k <= 7; k, x = k+1, x*10 {
		total += paths(x+k, x+k, k)
	}
	return total % mod
}
func main() { fmt.Println(solve()) }
