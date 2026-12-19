package main

import (
	"fmt"
)

func solve(n int64) int64 {
	const mod = 1008691207
	factorial, total := int64(1), int64(1)
	for i := int64(1); i < n; i++ {
		factorial = factorial * i % mod
		total += factorial
		if total >= mod {
			total -= mod
		}
	}
	return ((n-3)*total + 2) % mod
}
func main() { fmt.Println(solve(100000000)) }
