package main

import (
	"fmt"
	"math"
)

func logTwiceSinh(x float64) float64 {
	return x + math.Log1p(-math.Exp(-2*x))
}

func logCount(m, n int) float64 {
	if m > n {
		m, n = n, m
	}
	sum := 0.0
	// Collapse the product over the longer side using a Chebyshev polynomial.
	for i := 1; i < m; i++ {
		t := 2 * math.Asinh(math.Sin(math.Pi*float64(i)/float64(2*m)))
		sum += logTwiceSinh(float64(n)*t) - logTwiceSinh(t)
	}
	return sum / math.Ln10
}

func main() {
	power := logCount(100, 500)
	exponent := int(math.Floor(power))
	fmt.Printf("%.4fe%d\n", math.Pow(10, power-float64(exponent)), exponent)
}
