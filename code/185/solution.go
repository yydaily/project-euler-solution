package main

import (
	"fmt"
	"math/bits"
)

type clue struct {
	guess   string
	matches int
}

var clues = []clue{
	{"5616185650518293", 2},
	{"3847439647293047", 1},
	{"5855462940810587", 3},
	{"9742855507068353", 3},
	{"4296849643607543", 3},
	{"3174248439465858", 1},
	{"4513559094146117", 2},
	{"7890971548908067", 3},
	{"8157356344118483", 1},
	{"2615250744386899", 2},
	{"8690095851526254", 3},
	{"6375711915077050", 1},
	{"6913859173121360", 1},
	{"6442889055042768", 2},
	{"2321386104303845", 0},
	{"2326509471271448", 2},
	{"5251583379644322", 2},
	{"1748270476758276", 3},
	{"4895722652190306", 1},
	{"3041631117224635", 3},
	{"1841236454324589", 3},
	{"2659862637316867", 2},
}

type masks [16]int

func choose(n, k int) int {
	result := 1
	for i := 1; i <= k; i++ {
		result = result * (n - i + 1) / i
	}
	return result
}

func search(state masks, remaining int) (masks, bool) {
	if remaining == 0 {
		return state, true
	}

	// Branch on the clue with the fewest possible sets of matches.
	best, chosen, needed := 1<<16, 0, 0
	var positions [16]int
	count := 0
	for j, c := range clues {
		if remaining&(1<<j) == 0 {
			continue
		}
		need := c.matches
		var possible [16]int
		size := 0
		for i, mask := range state {
			bit := 1 << (c.guess[i] - '0')
			if mask == bit {
				need--
			} else if mask&bit != 0 {
				possible[size] = i
				size++
			}
		}
		if need < 0 || need > size {
			return state, false
		}
		cost := choose(size, need)
		if cost < best {
			best, chosen, needed = cost, j, need
			positions, count = possible, size
			if best == 1 {
				break
			}
		}
	}
	return assign(state, remaining^(1<<chosen), clues[chosen].guess, positions[:count], needed)
}

// Mark each optional position as a match or exclude its guessed digit.
func assign(state masks, remaining int, guess string, positions []int, need int) (masks, bool) {
	if len(positions) == 0 {
		return search(state, remaining)
	}
	i := positions[0]
	bit := 1 << (guess[i] - '0')
	if need > 0 {
		child := state
		child[i] = bit
		if result, ok := assign(child, remaining, guess, positions[1:], need-1); ok {
			return result, true
		}
	}
	if need < len(positions) {
		state[i] ^= bit
		return assign(state, remaining, guess, positions[1:], need)
	}
	return state, false
}

func main() {
	var state masks
	for i := range state {
		state[i] = 1023
	}
	result, ok := search(state, (1<<len(clues))-1)
	if !ok {
		panic("no solution")
	}
	for _, mask := range result {
		fmt.Print(bits.TrailingZeros(uint(mask)))
	}
	fmt.Println()
}
