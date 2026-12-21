package main

import (
	"fmt"
	"math"
)

const mod = 1000000007

func squares(k int) int { return k * (k + 1) % mod * (2*k + 1) % mod * 166666668 % mod }

func visit(primes []int, composite []bool, n, start, mask int) int {
	total := 0
	if mask != 0 && mask%2 == 0 {
		for _, p := range primes[start:] {
			if p*p > n {
				break
			}
			q := p ^ mask
			if q > p && !composite[q] && p*q <= n {
				limit := int(math.Sqrt(float64(n / (p * q))))
				total += p * q % mod * squares(limit) % mod
			}
		}
	}
	for i := start; i < len(primes); i++ {
		p := primes[i]
		if p > 50000 || p*p*p > n {
			break
		}
		total += p * visit(primes, composite, n/p, i+1, mask^p) % mod
	}
	return total % mod
}

func solve(n int) int {
	root := int(math.Sqrt(float64(n)))
	composite := make([]bool, 1<<24)
	var primes []int
	for p := 2; p < len(composite); p++ {
		if composite[p] {
			continue
		}
		if p <= root {
			primes = append(primes, p)
		}
		for j := p * p; j < len(composite); j += p {
			composite[j] = true
		}
	}
	return (squares(root) + visit(primes, composite, n, 0, 0)) % mod
}

func main() {
	fmt.Println(solve(100000000000000))
}
