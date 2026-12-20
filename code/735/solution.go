package main

import (
	"fmt"
	"math"
)

func triples(x int64) int64 {
	total, b := int64(0), int64(1)
	for ; b*b*b <= x; b++ {
		q := x / b
		s := int64(math.Sqrt(float64(q)))
		for a := b; a <= s; a++ {
			terms := (q/a + 1) / 2
			total += terms
			if a >= 2*b {
				total += terms
			}
		}
		cut := max(s, 2*b-1)
		for t := int64(1); t <= s; t += 2 {
			top := q / t
			total += top - s + max(0, top-cut)
		}
	}
	// For larger b, the odd factor t must be small.
	for t := int64(1); t <= x/(b*b); t += 2 {
		q := x / t
		s := int64(math.Sqrt(float64(q)))
		for j := b; j <= s; j++ {
			top := q / j
			total += top - j + 1 + max(0, top-2*j+1)
		}
	}
	return total
}
func solve(n int64) int64 {
	r := int64(math.Sqrt(float64(n)))
	mu := make([]int64, r+1)
	for i := range mu {
		mu[i] = 1
	}
	for p := int64(3); p <= r; p += 2 {
		if mu[p] != 1 {
			continue
		}
		for j := p; j <= r; j += 2 * p {
			mu[j] *= -p
		}
		for j := p * p; j <= r; j += 2 * p * p {
			mu[j] = 0
		}
	}
	var total int64
	for k := int64(1); k <= r; k += 2 {
		if mu[k] == 0 {
			continue
		}
		term := triples(n / (k * k))
		if mu[k] > 0 {
			total += term
		} else {
			total -= term
		}
	}
	return total
}
func main() { fmt.Println(solve(1_000_000_000_000)) }
