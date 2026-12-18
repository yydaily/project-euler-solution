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
	composite := make([]bool, bound/2+1)
	for p := 3; p*p <= bound; p += 2 {
		if composite[p/2] {
			continue
		}
		for j := p * p; j <= bound; j += 2 * p {
			composite[j/2] = true
		}
	}
	var primes []int
	excluded := make([]bool, root+1)
	for p := 5; p <= bound; p += 4 {
		if composite[p/2] {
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
