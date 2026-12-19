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
	// Floors without incoming edges, then isolated proper cycles.
	total := n * (n - 1) % mod * power(n-2, n-1) % mod
	inv := make([]int32, n)
	inv[1] = 1
	falling := n
	for k := int64(2); k <= n-2; k++ {
		inv[k] = int32(mod - mod/k*int64(inv[mod%k])%mod)
		falling = falling * (n - k + 1) % mod
		cycles := falling * int64(inv[k]) % mod
		total += cycles * power(n-k-1, n-k) % mod
	}
	return total % mod
}
func main() { fmt.Println(solve(12344321)) }
