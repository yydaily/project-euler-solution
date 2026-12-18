package main

import "fmt"

func probability(k, n int) float64 {
	// Start with no pairs, then replace two single defects by a pair.
	term := 1.0
	for i := 0; i < k; i++ {
		term *= float64(n-i) / float64(n)
	}
	safe := term
	for pairs := 0; pairs < k/2; pairs++ {
		singles := float64(k - 2*pairs)
		term *= singles * (singles - 1) / (2 * float64(pairs+1) * float64(n-k+pairs+1))
		safe += term
	}
	return 1 - safe
}

func main() { fmt.Printf("%.10f\n", probability(20000, 1000000)) }
