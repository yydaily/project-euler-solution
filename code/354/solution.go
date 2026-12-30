package main

import (
	"fmt"
	"math"
)

func countForms(bound int64, primes []int64, prefix []int64) int64 {
	var total int64
	// Split-prime exponents (2, 2, 1), with the squared primes ordered.
	for i, p := range primes {
		if p*p*p*p > bound {
			break
		}
		for _, q := range primes[i+1:] {
			rest := bound / (p * p) / (q * q)
			if rest < 7 {
				break
			}
			for _, t := range primes {
				if t > rest {
					break
				}
				if t != p && t != q {
					total += prefix[rest/t]
				}
			}
		}
	}
	// The remaining feasible exponent pairs are (12, 1) and (7, 2).
	for _, pair := range [][2]int{{12, 1}, {7, 2}} {
		for _, p := range primes {
			rest := bound
			for i := 0; i < pair[0]; i++ {
				rest /= p
			}
			if rest == 0 {
				break
			}
			for _, q := range primes {
				m := q
				if pair[1] == 2 {
					m *= q
				}
				if m > rest {
					break
				}
				if q != p {
					total += prefix[rest/m]
				}
			}
		}
	}
	return total
}
func main() {
	const limit = 500000000000
	bound := int64(limit / math.Sqrt(3))
	top := bound / (7 * 7 * 13 * 13)
	// Only 6*i+1 can be a split prime. Every prime p > 3 has p^2 == 1 mod 6.
	root, size := int64(math.Sqrt(float64(top))), (top-1)/6+1
	composite, excluded := make([]bool, root+1), make([]bool, size)
	for p := int64(2); p <= root; p++ {
		if composite[p] {
			continue
		}
		for j := p * p; j <= root; j += p {
			composite[j] = true
		}
		if p > 3 {
			for i := p * p / 6; i < size; i += p {
				excluded[i] = true
			}
		}
	}
	var primes []int64
	for i := int64(1); i < size; i++ {
		if !excluded[i] {
			primes = append(primes, 6*i+1)
		}
	}
	cap := top / 19
	prefix := make([]int64, cap+1)
	for _, p := range primes {
		if p > cap {
			break
		}
		for j := p; j <= cap; j += p {
			prefix[j] = 1
		}
	}
	for i := 1; i < len(prefix); i++ {
		prefix[i] = prefix[i-1] + 1 - prefix[i]
	}
	fmt.Println(countForms(bound, primes, prefix) + countForms(limit/3, primes, prefix))
}
