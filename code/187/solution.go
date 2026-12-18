package main

import (
	"fmt"
	"math"
)

func main() {
	const limit = 100000000 - 1
	root := int(math.Sqrt(limit))
	// small[v] counts up to v, large[i] counts up to floor(limit/i).
	small, large := make([]int, root+1), make([]int, root+1)
	for i := 1; i <= root; i++ {
		small[i] = i - 1
		large[i] = limit/i - 1
	}
	for p := 2; p <= root; p++ {
		if small[p] == small[p-1] {
			continue
		}
		before := small[p-1]
		// Update in descending order of the bound to read the previous counts.
		for i := 1; i <= root && limit/i >= p*p; i++ {
			v := limit / (i * p)
			if v <= root {
				large[i] -= small[v] - before
			} else {
				large[i] -= large[i*p] - before
			}
		}
		for v := root; v >= p*p; v-- {
			small[v] -= small[v/p] - before
		}
	}
	total := 0
	for p := 2; p <= root; p++ {
		// Count prime partners q with p <= q <= floor(limit/p).
		if small[p] > small[p-1] {
			total += large[p] - small[p-1]
		}
	}
	fmt.Println(total)
}
