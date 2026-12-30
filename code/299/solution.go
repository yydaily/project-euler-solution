package main

import (
	"fmt"
	"math"
)

func count(limit int) int64 {
	bound := limit - 1
	root := int(math.Sqrt(float64(bound)))
	factor, blocked := make([]int, root+1), make([]int, root+1)
	for p := 3; p <= root; p += 2 {
		if factor[p] != 0 {
			continue
		}
		for m := p; m <= root; m += 2 * p {
			factor[m] = p
		}
	}
	var total int64
	for m := 1; m <= root; m += 2 {
		last := int(math.Sqrt(float64((bound+m*m)/2))) - m
		// Mark non-coprime n with the current m to reuse the table.
		for value := m; value > 1; {
			p := factor[value]
			for n := p; n <= last; n += p {
				blocked[n] = m
			}
			for value%p == 0 {
				value /= p
			}
		}
		for n := 1; n <= last; n++ {
			if blocked[n] == m {
				continue
			}
			base := m*m + 2*n*n
			cost := base + 4*m*n
			// Two orders for unequal sides, one for the symmetric case.
			total += int64(2*(bound/cost) + bound/(cost+base))
		}
	}
	return total
}

func main() { fmt.Println(count(100000000)) }
