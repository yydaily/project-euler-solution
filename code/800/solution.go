package main

import (
	"fmt"
	"math"
)

func solve(base, exponent int) int64 {
	limit := float64(exponent) * math.Log(float64(base))
	bound := int(limit/math.Ln2) + 1
	composite := make([]bool, (bound+1)/2)
	remaining := 0
	for p := 3; p <= bound; p += 2 {
		if composite[p/2] {
			continue
		}
		remaining++
		if p <= bound/p {
			for j := p * p; j <= bound; j += 2 * p {
				composite[j/2] = true
			}
		}
	}

	// Count odd primes in (p, q] without storing a list of primes.
	var total int64
	q := bound - (bound+1)%2
	for p := 2; remaining > 0; p++ {
		if p != 2 {
			if p%2 == 0 || composite[p/2] {
				continue
			}
			remaining--
		}
		logP := math.Log(float64(p))
		for q > p {
			if !composite[q/2] {
				first := float64(q) * logP
				if first <= limit && first+float64(p)*math.Log(float64(q)) <= limit {
					break
				}
				remaining--
			}
			q -= 2
		}
		total += int64(remaining)
	}
	return total
}

func main() {
	fmt.Println(solve(800800, 800800))
}
