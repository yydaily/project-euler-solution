package main

import "fmt"

func main() {
	const limit = 1000000
	best := make([]int, limit)
	for n := 2; n < limit; n++ {
		best[n] = (n-1)%9 + 1
	}

	for a := 2; a*a < limit; a++ {
		score := best[a]
		if score > (a-1)%9+1 {
			continue // A better split rules out a as a single factor.
		}
		for b := a; a*b < limit; b++ {
			if candidate := score + best[b]; candidate > best[a*b] {
				best[a*b] = candidate
			}
		}
	}
	total := 0
	for _, score := range best {
		total += score
	}
	fmt.Println(total)
}
