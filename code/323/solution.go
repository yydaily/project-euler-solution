package main

import (
	"fmt"
	"math"
)

func expected(bits int) float64 {
	total, missing := 0.0, 1.0
	// For 32 bits the tail after 64 rounds is at most 32 * 2^-63.
	for k := 0; k < 64; k++ {
		total += 1 - math.Pow(1-missing, float64(bits))
		missing /= 2
	}
	return total
}

func main() { fmt.Printf("%.10f\n", expected(32)) }
