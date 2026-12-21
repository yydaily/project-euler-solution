package main

import (
	"fmt"
)

func solve(n int) int64 {
	value := make([]int, n+1)
	ways := make([][]int64, n+1)
	for i := range ways {
		ways[i] = make([]int64, 2*n+1)
	}
	ways[0][n] = 1
	for k := 1; k <= n; k++ {
		child := 2 * value[(k-1)/2]
		if k%2 == 1 {
			value[k] = max(0, child+1)
		} else {
			value[k] = min(0, child-1)
		}
		for s := k; s <= n; s++ {
			for v := k - s; v <= s-k; v++ {
				ways[s][n+v+value[k]] += ways[s-k][n+v]
			}
		}
	}
	var answer int64
	for _, count := range ways[n][:n+1] {
		answer += count
	}
	return answer
}

func main() {
	fmt.Println(solve(300))
}
