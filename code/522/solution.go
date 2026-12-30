package main

import (
	"fmt"
)

const mod int64 = 135707531

func power(x, e int64) int64 {
	value := int64(1)
	for ; e > 0; e >>= 1 {
		if e&1 != 0 {
			value = value * x % mod
		}
		x = x * x % mod
	}
	return value
}
func solve(n int64) int64 {
	// Keep one fraction for all cycle lengths, starting with the zero-indegree term.
	num := n * (n - 1) % mod * power(n-2, n-1) % mod
	den, falling := int64(1), n
	for k := int64(2); k <= n-2; k++ {
		falling = falling * (n - k + 1) % mod
		term := falling * power(n-k-1, n-k) % mod
		num = (num*k + den*term) % mod
		den = den * k % mod
	}
	return num * power(den, mod-2) % mod
}
func main() { fmt.Println(solve(12344321)) }
