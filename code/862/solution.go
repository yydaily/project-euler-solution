package main

import (
	"fmt"
)

func solve(n int) int64 {
	choose := make([][]int64, n+1)
	for i := 0; i <= n; i++ {
		choose[i] = make([]int64, n+1)
		choose[i][0] = 1
		for j := 1; j <= i; j++ {
			choose[i][j] = choose[i-1][j-1] + choose[i-1][j]
		}
	}
	single, pairs := make([]int64, n+1), make([]int64, n+1)
	single[0] = 1
	// Process zero last to exclude leading zeros.
	for digit := 1; digit <= 10; digit++ {
		for length := n; length >= 1; length-- {
			slots := length
			if digit == 10 {
				slots--
			}
			for add := 1; add <= slots; add++ {
				t := choose[slots][add]
				pairs[length] += t*t*pairs[length-add] + t*(t-1)/2*single[length-add]
				single[length] += t * single[length-add]
			}
		}
	}
	return pairs[n]
}

func main() {
	fmt.Println(solve(12))
}
