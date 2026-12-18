package main

import "fmt"

func main() {
	const limit = 1000000
	best := make([]int, limit)
	for n := 2; n < limit; n++ {
		best[n] = (n-1)%9 + 1
	}

	// The larger factor b is already optimal when its turn arrives.
	for b := 2; 2*b < limit; b++ {
		upper := (limit - 1) / b
		if b < upper {
			upper = b
		}
		for a := 2; a <= upper; a++ {
			if score := best[a] + best[b]; score > best[a*b] {
				best[a*b] = score
			}
		}
	}
	total := 0
	for _, score := range best {
		total += score
	}
	fmt.Println(total)
}
