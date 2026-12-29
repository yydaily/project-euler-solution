package main

import "fmt"

const limit = 12_000

func extend(best []int, product, k, start int) {
	last := 1 + (limit-k)/(product-1)
	for factor := start; factor <= last; factor++ {
		// k = product - sum + number of non-unit factors.
		nextK := k + (product-1)*(factor-1)
		value := product * factor
		best[nextK] = min(best[nextK], value)
		// Any further factor must be at least this one.
		if nextK+(value-1)*(factor-1) <= limit {
			extend(best, value, nextK, factor)
		}
	}
}

func main() {
	best := make([]int, limit+1)
	// [2, k] plus k - 2 ones gives a valid product of 2k.
	for k := 2; k <= limit; k++ {
		best[k] = 2 * k
	}
	for first := 2; 1+(first-1)*(first-1) <= limit; first++ {
		extend(best, first, 1, first)
	}

	seen := make([]bool, 2*limit+1)
	total := 0
	for _, value := range best[2:] {
		if !seen[value] {
			seen[value] = true
			total += value
		}
	}
	fmt.Println(total)
}
