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

func divisors(value int64) []int64 {
	var result []int64
	for d := int64(1); d*d <= value; d++ {
		if value%d != 0 {
			continue
		}
		result = append(result, d)
		if d*d != value {
			result = append(result, value/d)
		}
	}
	return result
}

func main() {
	// The first successful difference is minimal.
	for n := int64(1); ; n++ {
		difference := pentagonal(n)
		// 2P(n) = n(3n-1) = gap * (6j + 3gap - 1).
		// The two factors n and 3n-1 are coprime.
		right := divisors(3*n - 1)
		for _, a := range divisors(n) {
			for _, b := range right {
				gap := a * b
				if gap >= n {
					continue
				}
				sixJ := 2*difference/gap - 3*gap + 1
				if sixJ%6 != 0 {
					continue
				}
				if isPentagonal(2*pentagonal(sixJ/6) + difference) {
					fmt.Println(difference)
					return
				}
			}
		}
	}
}
