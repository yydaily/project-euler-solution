package main

import (
	"fmt"
)

func solve(n int64) int64 {
	if n == 1 {
		return 1
	}
	const mod = 1000000007
	prev, cur, cat, fact := int64(1), int64(3), int64(1), int64(1)
	for i := int64(2); i < n; i++ {
		nextCat := (4*i - 6) * cat % mod
		value := (4*cur + (i-1)*prev - 2*cat + 2*mod) % mod
		prev, cur = cur, (i*value-4*nextCat+4*mod)%mod
		cat = nextCat
		fact = fact * i % mod
	}
	// Unscale by (n-1)! with a single modular inverse.
	for e := mod - 2; e > 0; e >>= 1 {
		if e&1 != 0 {
			cur = cur * fact % mod
		}
		fact = fact * fact % mod
	}
	return cur
}
func main() { fmt.Println(solve(100_000_000)) }
