package main

import "fmt"

func main() {
	const limit = 100
	grouped := make([]bool, limit+1)
	total := 0

	for base := 2; base <= limit; base++ {
		if grouped[base] {
			continue
		}
		if base*base > limit {
			total += limit - 1
			continue
		}

		// For a = base^k, only the exponent k*b matters within this group.
		exponents := make(map[int]bool)
		k := 1
		for a := base; a <= limit; a *= base {
			grouped[a] = true
			for b := 2; b <= limit; b++ {
				exponents[k*b] = true
			}
			k++
		}
		total += len(exponents)
	}
	fmt.Println(total)
}
