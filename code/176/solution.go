package main

import "fmt"

func main() {
	// Each factor 2e + 1 of the divisor count determines one exponent.
	remaining := 2*47547 + 1
	var exponents []int
	for factor := 3; factor <= remaining; factor += 2 {
		for remaining%factor == 0 {
			exponents = append(exponents, (factor-1)/2)
			remaining /= factor
		}
	}

	// Assign the largest exponent to the smallest prime. The leg is twice the base.
	leg := int64(2)
	for i, prime := range []int64{2, 3, 5, 7, 11} {
		for e := exponents[len(exponents)-1-i]; e > 0; e-- {
			leg *= prime
		}
	}
	fmt.Println(leg)
}
