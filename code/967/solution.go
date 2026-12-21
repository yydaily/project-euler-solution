package main

import (
	"fmt"
)

func visit(primes []int, n, start, a, b, c int) int {
	total := n * a
	for i := start; i < len(primes); i++ {
		p := primes[i]
		if p > n {
			break
		}
		if p%3 == 1 {
			total += visit(primes, n/p, i+1, c-a, a-b, b-c)
		} else {
			total += visit(primes, n/p, i+1, b-a, c-b, a-c)
		}
	}
	return total
}
func solve(n, bound int) int {
	var primes []int
	for p := 2; p <= bound; p++ {
		prime := p != 3
		for j := 2; j*j <= p; j++ {
			if p%j == 0 {
				prime = false
			}
		}
		if prime {
			primes = append(primes, p)
		}
	}
	return visit(primes, n, 0, 1, 0, 0)
}

func main() {
	fmt.Println(solve(1000000000000000000, 120))
}
