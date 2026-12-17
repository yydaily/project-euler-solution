package main

import "fmt"

func choose(n, k int64) int64 {
	result := int64(1)
	for i := int64(1); i <= k; i++ {
		result = result * (n - i + 1) / i
	}
	return result
}

func main() {
	const digits = 100
	increasing := choose(digits+9, 9) - 1
	decreasing := choose(digits+10, 10) - 1 - digits
	// Nine constant-digit numbers of each length belong to both groups.
	fmt.Println(increasing + decreasing - 9*digits)
}
