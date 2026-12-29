package main

import (
	"fmt"
	"slices"
)

func main() {
	const limit = 1_000_000
	// Add divisors containing p, reusing smaller multiples of p already updated.
	sigma := make([]int, limit+1)
	for i := range sigma {
		sigma[i] = 1
	}
	for p := 2; p <= limit; p++ {
		if sigma[p] == 1 {
			for m := 1; m <= limit/p; m++ {
				sigma[p*m] += p * sigma[m]
			}
		}
	}

	// Positive = divisor sum, negative = negated 1-based position, zero = finished.
	var path []int
	bestLength, bestMember := 0, 0
	for start := 1; start <= limit; start++ {
		if sigma[start] == 0 {
			continue
		}
		path = path[:0]
		value := start
		for value > 0 && value <= limit && sigma[value] > 0 {
			path = append(path, value)
			successor := sigma[value] - value
			sigma[value] = -len(path)
			value = successor
		}

		if value > 0 && value <= limit && sigma[value] < 0 {
			cycle := path[-sigma[value]-1:]
			member := slices.Min(cycle)
			if len(cycle) > bestLength || (len(cycle) == bestLength && member < bestMember) {
				bestLength, bestMember = len(cycle), member
			}
		}
		for _, node := range path {
			sigma[node] = 0
		}
	}
	fmt.Println(bestMember)
}
