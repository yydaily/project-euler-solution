package main

import (
	"fmt"
)

func inverse(a, p int64) int64 {
	b, x, y := p, int64(1), int64(0)
	for b != 0 {
		x, y = y, x-a/b*y
		a, b = b, a%b
	}
	return (x + p) % p
}
func solve(n int) int64 {
	var primes []int64
	composite := make([]bool, n+1)
	for p := 2; p <= n; p++ {
		if composite[p] {
			continue
		}
		primes = append(primes, int64(p))
		if p <= n/p {
			for i := p * p; i <= n; i += p {
				composite[i] = true
			}
		}
	}
	residues, products, found := make([]int64, len(primes)), make([]int64, len(primes)), make([]int64, len(primes))
	for i := range products {
		products[i] = 1
	}
	var total int64
	for i, p := range primes {
		total += found[i]
		digit := (int64(i+1) + p - residues[i]) * inverse(products[i], p) % p
		// Update only primes not yet included in the CRT solution.
		for j := i + 1; j < len(primes); j++ {
			q := primes[j]
			residues[j] = (residues[j] + products[j]*digit) % q
			products[j] = products[j] * p % q
			if residues[j] == 0 {
				found[j] = q
			}
		}
	}
	return total
}
func main() { fmt.Println(solve(300000)) }
