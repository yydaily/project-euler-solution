package main

import (
	"fmt"
)

func roundedExpectation(n, k int64) int64 {
	pairs := k * n * (2*k - 1) * (2*k*n + k - 3)
	denominator := 3 * (k*n + k - 1)
	return k*n + (pairs+denominator/2)/denominator
}
func main() { fmt.Println(roundedExpectation(1000000, 10)) }
