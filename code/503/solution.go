package main

import (
	"fmt"
)

func solve(n int) float64 {
	// Normalize the expected rank by n+1.
	value := 0.5
	for i := n - 1; i > 0; i-- {
		k := int(value * float64(i+1))
		if k == 0 {
			break
		}
		value -= (value - float64(k+1)/(2*float64(i+1))) * float64(k) / float64(i)
	}
	return float64(n+1) * value
}
func main() { fmt.Printf("%.10f\n", solve(1000000)) }
