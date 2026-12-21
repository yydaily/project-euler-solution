package main

import (
	"fmt"
)

func solve(n int) int64 {
	const mod = 1234567891
	result := int64(1)
	if n >= 3 {
		result = 2
	} // Only M(3) differs from 1 at odd periods.
	a, b := int64(0), int64(1)
	for k := 1; k <= n/2; k++ {
		next := (a + b) % mod
		factor := b
		if k%2 == 1 {
			factor = (a + next) % mod
		}
		result = result * factor % mod
		a, b = b, next
	}
	return result
}

func main() {
	fmt.Println(solve(1000000))
}
