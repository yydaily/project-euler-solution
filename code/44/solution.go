package main

import (
	"fmt"
	"math"
)

func pentagonal(n int64) int64 {
	return n * (3*n - 1) / 2
}

func isPentagonal(value int64) bool {
	discriminant := 24*value + 1
	root := int64(math.Sqrt(float64(discriminant)))
	return root*root == discriminant && root%6 == 5
}

func main() {
	// Search differences in increasing order, so the first match is minimal.
	for n := int64(1); ; n++ {
		difference := pentagonal(n)
		// For gap = k - j, P(n) = P(k) - P(j) = P(gap) + 3 * gap * j.
		// Thus gap < n and gap = n (mod 3), since P(i) = i (mod 3).
		for gap := n - 3; gap > 0; gap -= 3 {
			remaining := difference - pentagonal(gap)
			if remaining%(3*gap) != 0 {
				continue
			}

			j := remaining / (3 * gap)
			if isPentagonal(2*pentagonal(j) + difference) {
				fmt.Println(difference)
				return
			}
		}
	}
}
