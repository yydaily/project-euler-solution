package main

import "fmt"

func primesOneModFour(bound int64) []int64 {
	composite := make([]bool, bound+1)
	for p := int64(2); p*p <= bound; p++ {
		if composite[p] {
			continue
		}
		for i := p * p; i <= bound; i += p {
			composite[i] = true
		}
	}
	var primes []int64
	for i := int64(5); i <= bound; i += 4 {
		if !composite[i] {
			primes = append(primes, i)
		}
	}
	return primes
}

func multiplyPower(base, p int64, exponent int, limit int64) int64 {
	for i := 0; i < exponent; i++ {
		if base > limit/p {
			return limit + 1
		}
		base *= p
	}
	return base
}

func solve(limit int64) int64 {
	// The smallest core is 5^3 * 13^2 * 17.
	primes := primesOneModFour(limit / (125 * 169))
	bound := limit / (125 * 169 * 17)
	excluded := make([]bool, bound+1)
	for _, p := range primes {
		if p > bound {
			break
		}
		for i := p; i <= bound; i += p {
			excluded[i] = true
		}
	}
	prefix := make([]int64, bound+1)
	for i := int64(1); i <= bound; i++ {
		prefix[i] = prefix[i-1]
		if !excluded[i] {
			prefix[i] += i
		}
	}
	var total int64
	for _, pair := range [][2]int{{10, 2}, {7, 3}, {3, 2}} {
		a, b := pair[0], pair[1]
		for _, p := range primes {
			power := multiplyPower(1, p, a, limit)
			if power > limit {
				break
			}
			for _, q := range primes {
				base := multiplyPower(power, q, b, limit)
				if base > limit {
					break
				}
				if p == q {
					continue
				}
				if a != 3 {
					total += base * prefix[limit/base]
					continue
				}
				// Only the (3, 2, 1) pattern needs a third prime.
				for _, r := range primes {
					core := base * r
					if core > limit {
						break
					}
					if r != p && r != q {
						total += core * prefix[limit/core]
					}
				}
			}
		}
	}
	return total
}

func main() { fmt.Println(solve(100_000_000_000)) }
