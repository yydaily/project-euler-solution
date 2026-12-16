package main

import "fmt"

type group struct {
	first int64
	count int
}

func signature(value int64) int64 {
	// Each digit has a five-bit counter, enough for any 64-bit integer.
	var key int64
	for ; value > 0; value /= 10 {
		key += 1 << (5 * (value % 10))
	}
	return key
}

func main() {
	const target = 5
	n := int64(1)
	for limit := int64(10); ; limit *= 10 {
		groups := make(map[int64]group)
		for ; n*n*n < limit; n++ {
			cube := n * n * n
			key := signature(cube)
			g := groups[key]
			if g.count == 0 {
				g.first = cube
			}
			g.count++
			groups[key] = g
		}

		// Only a complete digit length gives the final size of each group.
		best := limit
		for _, g := range groups {
			if g.count == target && g.first < best {
				best = g.first
			}
		}
		if best < limit {
			fmt.Println(best)
			return
		}
	}
}
