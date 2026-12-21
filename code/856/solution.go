package main

import (
	"fmt"
)

var memo [5 * 14 * 14 * 14 * 14]float64

func expected(counts [5]int, last int) float64 {
	key, left := last, 0
	for r := 1; r <= 4; r++ {
		key = 14*key + counts[r]
		left += r * counts[r]
	}
	if left == 0 {
		return 0
	}
	if memo[key] > 0 {
		return memo[key]
	}
	value := 1.0
	for r := 1; r <= 4; r++ {
		ways := r * counts[r]
		if last == r {
			ways -= r
		}
		if ways == 0 {
			continue
		}
		next := counts
		next[r]--
		next[r-1]++
		value += float64(ways) * expected(next, r-1) / float64(left)
	}
	memo[key] = value
	return value
}

func solve() string { return fmt.Sprintf("%.8f", expected([5]int{0, 0, 0, 0, 13}, 0)) }

func main() {
	fmt.Println(solve())
}
