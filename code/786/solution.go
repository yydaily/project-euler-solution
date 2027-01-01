package main

import (
	"fmt"
	"math"
)

func triangle(t, b int64) int64 {
	var total int64
	for x := int64(1); x <= 5 && 9*x <= t; x++ {
		count := (t-9*x)/45 + 1
		total += count*((t-9*x)/b) - (45/b)*(count*(count-1)/2)
	}
	return total
}
func sector(t, bound int64, small, large []int64) int64 {
	total := triangle(t, 5) - triangle(t, 15)
	r := int64(math.Sqrt(float64(t)))
	for d := int64(2); d <= r; d++ {
		if d%3 == 0 {
			continue
		}
		q := t / d
		if q < int64(len(small)) {
			total -= small[q]
		} else {
			total -= large[bound/q]
		}
	}
	for q := int64(14); q <= t/(r+1); q++ {
		hi, lo := t/q, t/(q+1)
		total -= (hi - hi/3 - lo + lo/3) * small[q]
	}
	return total
}
func solve(n int64) int64 {
	bound := 3 * (n + 2) / 2
	r := int64(math.Sqrt(float64(bound)))
	small, large := make([]int64, r+1), make([]int64, r+1)
	// Sieve exact values of 9*x + 5*y, then form prefix counts.
	var previous int64
	for t := int64(14); t <= r; t++ {
		if t%3 == 0 {
			continue
		}
		count := triangle(t, 5) - triangle(t, 15)
		small[t] += count - previous
		previous = count
		for d := int64(2); d*t <= r; d++ {
			if d%3 != 0 {
				small[d*t] -= small[t]
			}
		}
	}
	for t := int64(14); t <= r; t++ {
		small[t] += small[t-1]
	}
	for i := r; i >= 1; i-- {
		if i%3 != 0 {
			large[i] = sector(bound/i, bound, small, large)
		}
	}
	return 4*large[1] + 2
}
func main() { fmt.Println(solve(1000000000)) }
