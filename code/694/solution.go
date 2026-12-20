package main

import (
	"fmt"
)

func visit(primes []int64, start int, bound int64) int64 {
	total := bound
	for i := start; i < len(primes); i++ {
		p := primes[i]
		cube := p * p * p
		if cube > bound {
			break
		}
		for q := bound / cube; q > 0; q /= p {
			total += visit(primes, i+1, q)
		}
	}
	return total
}
func solve(n int64) int64 {
	limit := int64(1)
	for (limit+1)*(limit+1)*(limit+1) <= n {
		limit++
	}
	composite := make([]bool, limit+1)
	var primes []int64
	for p := int64(2); p <= limit; p++ {
		if composite[p] {
			continue
		}
		primes = append(primes, p)
		for j := p * p; j <= limit; j += p {
			composite[j] = true
		}
	}
	return visit(primes, 0, n)
}
func main() { fmt.Println(solve(1000000000000000000)) }
