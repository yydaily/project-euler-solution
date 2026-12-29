package main

import (
	"fmt"
	"math/bits"
)

func main() {
	const limit = 100
	maxK := bits.Len(limit) - 1

	// Each group of k bases has the same set of exponents.
	seen := make([]bool, limit*maxK+1)
	counts := make([]int, maxK+1)
	for k := 1; k <= maxK; k++ {
		counts[k] = counts[k-1]
		for b := 2; b <= limit; b++ {
			if !seen[k*b] {
				seen[k*b] = true
				counts[k]++
			}
		}
	}

	grouped := make([]bool, limit+1)
	total := 0
	for base := 2; base <= limit; base++ {
		if grouped[base] {
			continue
		}
		k := 1
		for a := base; a <= limit/base; {
			a *= base
			grouped[a] = true
			k++
		}
		total += counts[k]
	}
	fmt.Println(total)
}
