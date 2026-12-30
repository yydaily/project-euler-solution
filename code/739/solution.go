package main

import (
	"fmt"
)

func solve(n int64) int64 {
	if n == 1 {
		return 1
	}
	const mod = 1000000007
	// At step i, lag = (i-1)*R[i-2] and negCat = -U[i-1] modulo mod.
	lag, cur, negCat, fact := int64(1), int64(3), int64(mod-1), int64(1)
	for i := int64(2); i < n; i++ {
		next := (i*(4*cur+lag) + (18*i-24)*negCat) % mod
		lag, cur = i*cur%mod, next
		negCat = (4*i - 6) * negCat % mod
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
