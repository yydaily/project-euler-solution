package main

import "fmt"

func main() {
	const limit = 1000000
	lengths := make([]int, limit)
	lengths[1] = 1
	best := int64(1)

	for start := int64(2); start < limit; start++ {
		if start%2 == 0 {
			lengths[start] = 1 + lengths[start/2]
		} else {
			// For odd n >= start, 3*n+1 is even and still above start.
			n := (3*start + 1) / 2
			steps := 2
			for n >= start {
				if n%2 != 0 {
					n = 3*n + 1
					steps++
				}
				n /= 2
				steps++
			}
			lengths[start] = steps + lengths[n]
		}
		if lengths[start] > lengths[best] {
			best = start
		}
	}
	fmt.Println(best)
}
