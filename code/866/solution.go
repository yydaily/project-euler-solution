package main

import (
	"fmt"
)

func solve(n int) int64 {
	const mod = 987654319
	expected := make([]int64, n+1)
	expected[0] = 1
	for k := 1; k <= n; k++ {
		var sum int64
		for left := 0; left < k; left++ {
			sum = (sum + expected[left]*expected[k-1-left]) % mod
		}
		expected[k] = int64(2*k-1) * sum % mod
	}
	return expected[n]
}

func main() {
	fmt.Println(solve(100))
}
