package main

import (
	"fmt"
	"math"
	"sort"
)

func choose3(n int64) int64 { return n * (n - 1) * (n - 2) / 6 }

func extend(primes []int, budget, product, parity int64) int64 {
	result := choose3((product + parity) / 2)
	if product >= 3 {
		// Group all final primes of exponent one.
		count := sort.Search(len(primes), func(i int) bool { return int64(primes[i]) > budget })
		result += choose3(product) * int64(count)
	}
	for i, prime := range primes {
		p := int64(prime)
		if p*p > budget {
			break
		}
		// Remove the exponent-one leaf already included in the group.
		result += extend(primes[i+1:], budget/p, 2*product, parity) - choose3(product)
		left := budget / (p * p)
		for e := int64(2); left > 0; e++ {
			result += extend(primes[i+1:], left, (e+1)*product, parity)
			left /= p
		}
	}
	return result
}

func solve(limit int64) int64 {
	cap := limit / 4
	root := int(math.Sqrt(float64(cap)))
	bound := int(cap / 25)
	if bound < root {
		bound = root
	}
	// Keep only 4*i+1 in the large sieve. Every odd p has p*p == 1 mod 4.
	small := int(math.Sqrt(float64(bound)))
	marked, composite := make([]bool, small+1), make([]bool, bound/4+1)
	for p := 3; p <= small; p += 2 {
		if marked[p] {
			continue
		}
		for j := p * p; j <= small; j += 2 * p {
			marked[j] = true
		}
		for i := p * p / 4; i <= bound/4; i += p {
			composite[i] = true
		}
	}
	var primes []int
	excluded := make([]bool, root+1)
	for p := 5; p <= bound; p += 4 {
		if composite[p/4] {
			continue
		}
		primes = append(primes, p)
		for j := p; j <= root; j += p {
			excluded[j] = true
		}
	}
	var total int64
	for t := int64(1); t <= int64(root); t += 2 {
		if excluded[t] {
			continue
		}
		parity := int64(0)
		for budget := cap / (t * t); budget >= 25; budget /= 2 {
			total += extend(primes, budget, 1, parity)
			parity ^= 1
		}
	}
	return total
}

func main() { fmt.Println(solve(10000000000)) }
