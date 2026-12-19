package main

import (
	"fmt"
)

func choose(n, k int64) int64 {
	result := int64(1)
	for i := int64(1); i <= k; i++ {
		result = result * (n - i + 1) / i
	}
	return result
}

func solve(n int64) int64 {
	m, r := n/3, n%3
	var row [4]int64
	for j := range row {
		row[j] = choose(3*int64(j)+r+3, 3)
	}
	var total int64
	for d := 0; d < 4; d++ {
		total += row[0] * choose(m+1, int64(d+2))
		for j := 0; j < 3-d; j++ {
			row[j] = row[j+1] - row[j]
		}
	}
	return total
}
func main() { fmt.Println(solve(12345)) }
