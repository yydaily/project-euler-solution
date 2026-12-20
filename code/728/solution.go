package main

import (
	"fmt"
)

func solve(n int) int64 {
	const mod = 1000000007
	phi := make([]int32, n+1)
	for i := range phi {
		phi[i] = int32(i)
	}
	for p := 2; p <= n; p++ {
		if phi[p] != int32(p) {
			continue
		}
		for j := p; j <= n; j += p {
			phi[j] -= phi[j] / int32(p)
		}
	}
	total, base := int64(2*n), int64(1) // k = n
	for m := 2; m <= n; m++ {
		base = 2 * base % mod
		weight := 2 * int64(phi[m])
		if m%2 == 1 {
			weight = 3 * int64(phi[m]) / 2
		}
		power, subtotal := base, base
		end := n / m
		for g := 2; g <= end; g++ {
			power = power * base % mod
			subtotal += power
		}
		total = (total + weight*(subtotal%mod)) % mod
	}
	return total
}
func main() { fmt.Println(solve(10_000_000)) }
