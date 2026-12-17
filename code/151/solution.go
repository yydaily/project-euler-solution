package main

import "fmt"

type state [4]int // Counts of A2, A3, A4 and A5.
var memo = make(map[state]float64)

func expected(sheets state) float64 {
	if sheets == (state{0, 0, 0, 1}) {
		return 0
	} // Exclude the last batch.
	if value, ok := memo[sheets]; ok {
		return value
	}
	total := 0
	for _, count := range sheets {
		total += count
	}
	result := 0.0
	if total == 1 {
		result = 1
	}
	for i, count := range sheets {
		if count == 0 {
			continue
		}
		next := sheets
		next[i]--
		for j := i + 1; j < len(next); j++ {
			next[j]++
		}
		result += float64(count) / float64(total) * expected(next)
	}
	memo[sheets] = result
	return result
}

func main() {
	fmt.Printf("%.6f\n", expected(state{1, 1, 1, 1}))
}
