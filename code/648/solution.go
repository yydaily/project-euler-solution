package main

import (
	"fmt"
)

func solve(n int) int64 {
	const mod = 1000000000
	power, term, skip := make([]int64, n+1), make([]int64, n+1), make([]int64, n+1)
	power[0], term[0] = 1, 1
	power[1], term[1] = mod-1, mod-1
	var total int64 // The coefficients of 1-rho sum to zero.
	for i := 1; i <= n; i++ {
		// B_i - B_(i-1) = rho*(1-rho)^(2*i-1).
		for j := 1; j <= n; j++ {
			skip[j] = (skip[j] + power[j-1]) % mod
		}
		for j := n; j >= i; j-- {
			var value int64
			for k := 1; k <= min(j-i+1, 2*i); k++ {
				value += term[j-k] * skip[k]
				if k%8 == 0 {
					value %= mod
				}
			}
			term[j] = value % mod
			total += term[j]
		}
		term[i-1] = 0
		for pass := 0; pass < 2; pass++ {
			for j := n; j >= 1; j-- {
				power[j] = (power[j] + mod - power[j-1]) % mod
			}
		}
	}
	return total % mod
}
func main() { fmt.Println(solve(1000)) }
