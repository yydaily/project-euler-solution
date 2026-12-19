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
	composite := make([]bool, top+1)
	for p := int64(2); p*p <= top; p++ {
		if composite[p] {
			continue
		}
		for j := p * p; j <= top; j += p {
			composite[j] = true
		}
	}
	var primes []int64
	for p := int64(7); p <= top; p += 3 {
		if !composite[p] {
			primes = append(primes, p)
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
