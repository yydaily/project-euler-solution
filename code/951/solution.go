package main

import (
	"fmt"
)

func solve(n int) int64 {
	ways, prev := make([]int64, n+1), make([]int64, n+1)
	for i := range ways {
		ways[i] = 1
	}
	prev[0] = 1
	var unfair int64
	for k := 1; k <= n; k++ {
		row := make([]int64, n+1)
		var prefix int64
		for s := 1; s <= n; s++ {
			ways[s] += ways[s-1]
			prefix += prev[s-1]
			row[s] = prefix
			if s >= 2 {
				row[s] -= prev[s-2]
			}
		}
		unfair += 2 * row[n] * (row[n] + prev[n])
		prev = row
	}
	return ways[n] - unfair
}

func main() {
	fmt.Println(solve(26))
}
