package main

import (
	"fmt"
)

func solve(n int) int64 {
	const mod int64 = 1123455689
	var sum, count int64 = 0, 1
	for i := 0; i < n; i++ {
		count = count * 10 % (9 * mod)
	}
	for d := int64(1); d <= 9; d++ {
		var weighted int64 = 1
		for i := 0; i < n; i++ {
			weighted = weighted * (100 - 9*d) % (9 * mod)
		}
		sum += (weighted + 9*mod - count) / 9
	}
	return sum % mod
}

func main() {
	fmt.Println(solve(18))
}
