package main

import "fmt"

func main() {
	// Index by the number of required symbols still missing after the first digit.
	counts := [4]int64{0, 0, 2, 13}
	var total int64
	for length := 2; length <= 16; length++ {
		var next [4]int64
		for m, count := range counts {
			next[m] += int64(16-m) * count
			if m > 0 {
				next[m-1] += int64(m) * count
			}
		}
		counts = next
		total += counts[0]
	}
	fmt.Printf("%X\n", total)
}
