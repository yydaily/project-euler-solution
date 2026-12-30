package main

import (
	"fmt"
	"math"
)

func main() {
	const limit = 100000000
	bound := int(math.Sqrt(limit))
	factor := make([]int, bound+1)
	blocked := make([]int, bound+1)
	for p := 2; p <= bound; p++ {
		if factor[p] != 0 {
			continue
		}
		for m := p; m <= bound; m += p {
			factor[m] = p
		}
	}
	total := limit / 3 // Equilateral triangles.
	for m := 2; m <= bound; m++ {
		// Mark non-coprime n with this row's m, without clearing previous rows.
		for value := m; value > 1; {
			p := factor[value]
			for n := p; n < m; n += p {
				blocked[n] = m
			}
			for value%p == 0 {
				value /= p
			}
		}
		for n := 1; n < m && m*(m+n) <= limit; n++ {
			if blocked[n] == m {
				continue
			}
			copies := limit / (m * (m + n))
			different := (m-n)%3 != 0
			// 60 degrees.
			if different {
				total += copies / 3
			} else {
				total += copies
			}
			if copies < 2 {
				continue
			}
			if (m-n)%2 != 0 {
				total += copies / 2
			} // 90 degrees.
			if different {
				total += limit / ((2*m + n) * (m + n))
			} // 120 degrees.
		}
	}
	fmt.Println(total)
}
