package main

import (
	"fmt"
)

func solve(root int64) int64 {
	n := root * root
	small, large := make([]int64, root+1), make([]int64, root+1)
	for i := int64(1); i <= root; i++ {
		small[i] = i - 1
		large[i] = n/i - 1
	}
	for p := int64(2); p <= root; p++ {
		if small[p] == small[p-1] {
			continue
		}
		before, square := small[p-1], p*p
		for i := int64(1); i <= root && i <= n/square; i++ {
			j := i * p
			if j <= root {
				large[i] -= large[j] - before
			} else {
				large[i] -= small[n/j] - before
			}
		}
		for i := root; i >= square; i-- {
			small[i] -= small[i/p] - before
		}
	}
	total := n
	for i := int64(1); i <= root; i++ {
		total -= large[i] - small[i-1]
	}
	return total
}
func main() { fmt.Println(solve(100000)) }
