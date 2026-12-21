package main

import (
	"fmt"
)

const mod int64 = 989898989

func inverse(x int64) int64 {
	result := int64(1)
	for e := mod - 2; e > 0; e /= 2 {
		if e%2 == 1 {
			result = result * x % mod
		}
		x = x * x % mod
	}
	return result
}

func solve(n int) int64 {
	fact, inv, choose := make([]int64, n+1), make([]int64, n+1), make([]int64, n+1)
	fact[0] = 1
	for i := 1; i <= n; i++ {
		fact[i] = fact[i-1] * int64(i) % mod
	}
	inv[n] = inverse(fact[n])
	for i := n; i >= 1; i-- {
		inv[i-1] = inv[i] * int64(i) % mod
	}
	for i := 0; i <= n; i++ {
		choose[i] = fact[n] * inv[i] % mod * inv[n-i] % mod
	}
	// Extract x^(4n) from (1+x^5)^n (1+x^3)^n.
	var total int64
	for i := 0; 5*i <= 4*n; i++ {
		rest := 4*n - 5*i
		if rest%3 == 0 && rest <= 3*n {
			total = (total + choose[i]*choose[rest/3]) % mod
		}
	}
	return total
}

func main() {
	fmt.Println(solve(9898))
}
