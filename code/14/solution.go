package main

import "fmt"

func main() {
	const limit = 1000000
	lengths := make([]int, limit)
	lengths[1] = 1
	best := int64(1)

	for start := int64(2); start < limit; start++ {
		n := start
		steps := 0
		// All smaller starting numbers already have a known chain length.
		for n >= start {
			if n%2 == 0 {
				n /= 2
			} else {
				n = 3*n + 1
			}
			steps++
		}

		lengths[start] = steps + lengths[n]
		if lengths[start] > lengths[best] {
			best = start
		}
	}
	fmt.Println(best)
}
