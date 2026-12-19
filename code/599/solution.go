package main

import (
	"fmt"
)

func multisets(types int64) int64 {
	result := int64(1)
	for i := int64(1); i <= 8; i++ {
		result = result * (types + i - 1) / i
	}
	return result
}

func solve(n int64) int64 {
	types := (n*n*n + 2*n) / 3
	return multisets(types) + 2*multisets(types-n)
}
func main() { fmt.Println(solve(10)) }
