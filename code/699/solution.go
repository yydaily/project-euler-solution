package main

import (
	"fmt"
)

type search struct {
	limit int64
	seen  map[int64]bool
}

func (s search) extend(p, n, sigma, power3 int64) int64 {
	if n%p == 0 {
		return 0
	}
	bound := s.limit / n
	var total int64
	power, factor := p, p+1
	for power <= bound {
		total += s.visit(n*power, sigma*factor, power3)
		if power > bound/p {
			break
		}
		power *= p
		factor += power
	}
	return total
}
func gcd(a, b int64) int64 {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}
func (s search) visit(n, sigma, power3 int64) int64 {
	if s.seen[n] || sigma%power3 == 0 {
		return 0
	}
	s.seen[n] = true
	m := n / power3
	missing := m / gcd(m, sigma)
	var total int64
	if missing == 1 {
		total = n
	}
	bound := s.limit / n
	// The remaining factor R has sigma(R) < 3*R <= 3*bound.
	if bound < 5 || missing >= 3*bound {
		return total
	}
	// Only add primes dividing the divisor sum of the current number.
	x := sigma
	for x%2 == 0 {
		x /= 2
	}
	for x%3 == 0 {
		x /= 3
	}
	for p := int64(5); p <= bound && p*p <= x; p += 2 {
		if x%p != 0 {
			continue
		}
		total += s.extend(p, n, sigma, power3)
		for x%p == 0 {
			x /= p
		}
	}
	if x >= 5 && x <= bound {
		total += s.extend(x, n, sigma, power3)
	}
	return total
}
func solve(limit int64) int64 {
	s := search{limit, make(map[int64]bool)}
	var ans int64
	for three := int64(3); three <= limit; three *= 3 {
		for two := int64(1); two*three <= limit; two *= 2 {
			sigma := (2*two - 1) * ((3*three - 1) / 2)
			clear(s.seen) // The exponents of 2 and 3 never change.
			ans += s.visit(two*three, sigma, three)
		}
	}
	return ans
}
func main() { fmt.Println(solve(100000000000000)) }
