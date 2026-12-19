package main

import (
	"fmt"
	"math"
)

func emptyFraction(n int64) float64 {
	// The combined tail and endpoint correction are below 1e-20 for n >= 32.
	if n >= 32 {
		return (1 + math.Exp(-2)) / 2
	}
	term, sum := 1.0, 1.0
	for k := int64(1); k <= n-3; k++ {
		term *= -2 / float64(k)
		sum += term
	}
	return (1+sum)/2 - term/float64(n)
}

func main() { fmt.Printf("%.14f\n", emptyFraction(1000000000000000000)) }
