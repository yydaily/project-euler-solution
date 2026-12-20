package main

import (
	"fmt"
)

const mod int64 = 1000000007

func power(a, e int64) int64 {
	result := int64(1)
	for ; e > 0; e >>= 1 {
		if e&1 != 0 {
			result = result * a % mod
		}
		a = a * a % mod
	}
	return result
}
func solve(k, n int64) int64 {
	ratio := power(500000004, 2*(n/k))
	term := power(2, n)
	total, fact := term, int64(1)
	for i := int64(1); i <= k/2; i++ {
		j := k - 2*i + 1
		term = term * (j * (j + 1) % mod) % mod * ratio % mod
		total = (total*(i*i%mod) + term) % mod
		fact = fact * i % mod
	}
	return total * power(fact*fact%mod, mod-2) % mod
}
func main() { fmt.Println(solve(100_000_000, 10_000_000_000_000_000)) }
