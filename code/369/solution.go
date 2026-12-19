package main

import (
	"fmt"
	"math/bits"
)

type counts [14]int64

func extend(state, suits int) int {
	// Read only the old bits, so at most one card of this rank is matched.
	result := state
	if suits&1 != 0 {
		result |= (state & 0x5555) << 1
	}
	if suits&2 != 0 {
		result |= (state & 0x3333) << 2
	}
	if suits&4 != 0 {
		result |= (state & 0x0F0F) << 4
	}
	if suits&8 != 0 {
		result |= (state & 0x00FF) << 8
	}
	return result
}

func main() {
	// Bit m means suit subset m can be matched to distinct ranks.
	dp := map[int]*counts{1: {1}}
	for rank := 0; rank < 13; rank++ {
		next := make(map[int]*counts)
		for state, ways := range dp {
			for suits := 0; suits < 16; suits++ {
				size := bits.OnesCount(uint(suits))
				key := extend(state, suits)
				if next[key] == nil {
					next[key] = new(counts)
				}
				for n := 0; n+size <= 13; n++ {
					next[key][n+size] += ways[n]
				}
			}
		}
		dp = next
	}
	var total int64
	for state, ways := range dp {
		if state&(1<<15) != 0 {
			for n := 4; n <= 13; n++ {
				total += ways[n]
			}
		}
	}
	fmt.Println(total)
}
