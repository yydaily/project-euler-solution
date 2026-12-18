package main

import (
	"fmt"
	"math"
)

// Sum multiples of d in (low, high].
func multiples(d, low, high int64) int64 {
	first := low/d + 1
	last := high / d
	return d * ((first + last) * (last - first + 1) / 2)
}

func solve(limit int64) int64 {
	// Bertrand's postulate guarantees a prime beyond sqrt(limit) in this sieve.
	bound := 2 * int64(math.Sqrt(float64(limit)))
	composite := make([]bool, bound+1)
	for p := int64(2); p*p <= bound; p++ {
		if composite[p] {
			continue
		}
		for j := p * p; j <= bound; j += p {
			composite[j] = true
		}
	}

	var total int64
	p := int64(2)
	for q := int64(3); q <= bound; q += 2 {
		if composite[q] {
			continue
		}
		low := p * p
		high := q*q - 1
		if high > limit {
			high = limit
		}
		total += multiples(p, low, high) + multiples(q, low, high)
		if p*q <= high {
			total -= 2 * p * q
		}
		if q*q > limit {
			break
		}
		p = q
	}
	return total
}

func main() { fmt.Println(solve(999_966_663_333)) }
