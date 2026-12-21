package main

import (
	"fmt"
)

const mod int64 = 1000000007

func triangle(x int64) int64 {
	if x <= 0 {
		return 0
	}
	x %= mod
	return x * (x + 1) % mod * ((mod + 1) / 2) % mod
}

func solve(n int64) int64 {
	pairs := triangle(n + 1)
	var result int64
	for bit := int64(1); bit <= n; bit *= 2 {
		q, r, d := n/(2*bit), n%(2*bit), bit%mod
		partial := (triangle(r+1) + 2*mod - 2*triangle(r+1-bit)) % mod
		full := triangle(q) * d % mod * d % mod
		zero := (full + (q+1)%mod*partial) % mod
		result = (result + 2*d*((pairs+mod-zero)%mod)) % mod
	}
	return result
}
func main() { fmt.Println(solve(1000000000000000000)) }
