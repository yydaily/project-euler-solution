package main

import (
	"fmt"
	"math"
)

func area(r float64) float64 {
	return r*r*(math.Pi/4-math.Asin(1/r)) - math.Sqrt(r*r-1) + 1
}

func expected(n int) float64 {
	// Combine the two weights for each intermediate radius first.
	sum, correction := area(float64(n)+0.5)/float64(n), 0.0
	for k := 1; k < n; k++ {
		term := area(float64(k)+0.5)/(float64(k)*float64(k+1)) - correction
		next := sum + term
		correction = (next - sum) - term
		sum = next
	}
	return sum
}

func main() { fmt.Printf("%.5f\n", expected(100000)) }
