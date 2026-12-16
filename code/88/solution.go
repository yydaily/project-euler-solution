package main

import "fmt"

const limit = 12_000

func extend(best []int, product, k, start int) {
	for factor := start; product*factor <= 2*limit; factor++ {
		// k = product - sum + number of non-unit factors.
		nextK := k + (product-1)*(factor-1)
		if nextK > limit {
			break
		}
		value := product * factor
		best[nextK] = min(best[nextK], value)
		extend(best, value, nextK, factor)
	}
}

func main() {
	best := make([]int, limit+1)
	// [2, k] plus k - 2 ones gives a valid product of 2k.
	for k := 2; k <= limit; k++ {
		best[k] = 2 * k
	}
	for first := 2; first*first <= 2*limit; first++ {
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
