package main

import "fmt"

func solve(n int64, m int) int64 {
	full, tail := n/int64(6*m), int(n%int64(6*m))
	counts := make([]int64, m)
	counts[0] = 1
	prefix := 0
	for k := 0; k < m && (full > 0 || 6*k < tail); k++ {
		block := [6]int{4*k + 1, 3*k + 1, k, 6*k + 3, k, 3*k + 3}
		for j, value := range block {
			prefix = (prefix + value) % m
			counts[prefix] += full
			if 6*k+j < tail {
				counts[prefix]++
			}
		}
	}
	var total int64
	for _, c := range counts {
		total += c * (c - 1) / 2
	}
	return total
}

func main() { fmt.Println(solve(1000000000000, 1000000)) }
