package main

import (
	"fmt"
)

const mod = 1000000007

func power(a, b int) int {
	v := 1
	for ; b > 0; b /= 2 {
		if b%2 == 1 {
			v = v * a % mod
		}
		a = a * a % mod
	}
	return v
}
func solve(n int) int {
	total := 0
	for d := 1; d <= n; d++ {
		q, r := (n-1)/d, (n-1)%d
		a := power(q, d-1-r) * power(q+1, r+1) % mod
		total = (total + (1+q*q)%mod*a) % mod
	}
	// Sum j^(d+1) over d*j < n in the other order.
	total = (total + mod - 2*(n-1)) % mod
	for j := 2; j < n; j++ {
		limit := (n - 1) / j
		series := (power(j, limit) + mod - 1) * power(j-1, mod-2) % mod
		term := 2 * j * j % mod * series % mod
		total = (total + mod - term) % mod
	}
	return total
}

func main() {
	fmt.Println(solve(1000000))
}
