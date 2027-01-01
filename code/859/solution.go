package main

import (
	"fmt"
)

func solve(n int) int64 {
	value := make([]int, n+1)
	ways := make([][]int64, n+1)
	for i := range ways {
		ways[i] = make([]int64, n/2+1)
	}
	ways[0][0] = 1
	for k := 1; k <= n; k++ {
		child := 2 * value[(k-1)/2]
		if k%2 == 1 {
			value[k] = max(0, child+1)
		} else {
			value[k] = min(0, child-1)
		}
		// Store score + floor(s/2), which never decreases when adding a pile.
		for s := k; s <= n; s++ {
			shift := s/2 - (s-k)/2 + value[k]
			high := min(3*(s-k)/2, (n-s%2)/2-shift)
			for i := 0; i <= high; i++ {
				ways[s][i+shift] += ways[s-k][i]
			}
		}
	}
	var answer int64
	for _, count := range ways[n] {
		answer += count
	}
	return answer
}

func main() {
	fmt.Println(solve(300))
}
