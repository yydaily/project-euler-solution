package main

import (
	"fmt"
)

func power2(exp, mod int64) int64 {
	var value, base int64 = 1, 2
	for exp > 0 {
		if exp&1 != 0 {
			value = value * base % mod
		}
		base = base * base % mod
		exp >>= 1
	}
	return value
}

func solve() int64 {
	const n, k, mod int64 = 100000007, 10007, 100000000
	if power2(n, n) != 2 {
		panic("reduction needed")
	}
	d := (power2(n, mod) - 1 + mod) % mod
	num := power2(n-k, mod) * (((k-1)*d + n) % mod) % mod
	return num * d % mod * d % mod
}
func main() { fmt.Printf("%08d\n", solve()) }
