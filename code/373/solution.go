package main

import "fmt"

func visit(primes []int, n int64, start int, d, pairs, single, equal int64) int64 {
	var total int64
	for i := start; i < len(primes); i++ {
		p := int64(primes[i])
		value := d * p
		if value > n {
			break
		}
		for e := int64(1); value <= n; e++ {
			// Local differences from exponent e-1 to e.
			h, g := pairs*6*e, single*2
			var u int64
			if e%2 == 0 {
				u = equal * 2
			}
			count := (2*h - 3*g + 3*u) / 6
			q := n / value
			total += count * value * (q * (q + 1) / 2)
			if q > p {
				total += visit(primes, n, i+1, value, h, g, u)
			}
			value *= p
		}
	}
	return total
}

func solve(n int) int64 {
	composite := make([]bool, n+1)
	for p := 2; p*p <= n; p++ {
		if !composite[p] {
			for r := p * p; r <= n; r += p {
				composite[r] = true
			}
		}
	}

	var primes []int
	for p := 5; p <= n; p += 4 {
		if !composite[p] {
			primes = append(primes, p)
		}
	}
	return visit(primes, int64(n), 0, 1, 1, 1, 1)
}

func main() { fmt.Println(solve(10000000)) }
