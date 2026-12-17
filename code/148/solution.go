package main

import "fmt"

func main() {
	const rows = 1_000_000_000
	place := 1
	for place <= rows/7 {
		place *= 7
	}

	// total covers smaller prefixes, weight tracks the equal prefix.
	var total, weight int64 = 0, 1
	for ; place > 0; place /= 7 {
		digit := int64(rows / place % 7)
		total = total*28 + weight*digit*(digit+1)/2
		weight *= digit + 1
	}
	fmt.Println(total)
}
