package main

import (
	"fmt"
	"slices"
)

func main() {
	const limit = 1_000_000
	successor := make([]int, limit+1)
	for d := 1; d <= limit/2; d++ {
		for m := 2 * d; m <= limit; m += d {
			successor[m] += d
		}
	}

	// 0 = unseen, -1 = finished, positive = 1-based position on this path.
	position := make([]int, limit+1)
	var path []int
	bestLength, bestMember := 0, 0
	for start := 1; start <= limit; start++ {
		if position[start] != 0 {
			continue
		}
		path = path[:0]
		value := start
		for value > 0 && value <= limit && position[value] == 0 {
			path = append(path, value)
			position[value] = len(path)
			value = successor[value]
		}

		if value > 0 && value <= limit && position[value] > 0 {
			cycle := path[position[value]-1:]
			member := slices.Min(cycle)
			if len(cycle) > bestLength || (len(cycle) == bestLength && member < bestMember) {
				bestLength, bestMember = len(cycle), member
			}
		}
		for _, node := range path {
			position[node] = -1
		}
	}
	fmt.Println(bestMember)
}
