package main

import "fmt"

const mod int64 = 1000000000

func solve(n int64) int64 {
	var total int64
	for h := int64(2); h <= n; h *= 2 {
		m := min(h, n-h+1)
		a, b := m, m-1
		if a%2 == 0 {
			a /= 2
		} else {
			b /= 2
		}
		pairs := a % mod * (b % mod) % mod
		total = (total + pairs*((2*h-3)%mod) + pairs*((m-1)%mod)) % mod
		// Each bit contributes once per pair with different bits.
		for bit := int64(1); bit < m; bit *= 2 {
			ones := m/(2*bit)*bit + max(0, m%(2*bit)-bit)
			total = (total + bit%mod*(ones%mod)%mod*((m-ones)%mod)) % mod
		}
		// Remove the pairs (2j, 2j+1) with XOR equal to one.
		q := m / 2
		total = (total - q%mod*((2*h-1)%mod) - 2*(q%mod)*((q-1)%mod)) % mod
	}
	return (total + mod) % mod
}
func main() { fmt.Printf("%09d\n", solve(1000000000000000000)) }
