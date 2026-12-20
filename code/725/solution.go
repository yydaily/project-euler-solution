package main

import (
	"fmt"
)

func solve(n int) int64 {
	const mod = 10_000_000_000_000_000
	var ways [10]int64
	ways[0] = 1
	for i := 1; i < n; i++ {
		for d := 1; d <= 9; d++ {
			ways[d] = (ways[d] + ways[d-1]) % mod
		}
	}
	var column, total int64
	for d := int64(1); d <= 9; d++ {
		column = (column + d*(2*ways[d]+mod-int64(n-1))) % mod
	}
	for i := 0; i < n && i < 16; i++ {
		total = (10*total + column) % mod
	}
	return total
}
func main() { fmt.Println(solve(2020)) }
