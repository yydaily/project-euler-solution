package main

import "fmt"

func main() {
	mean, variance := 1.0, 0.0
	for _, d := range []float64{4, 6, 8, 12, 20} {
		// Condition on the previous sum, which is the new number of dice.
		face := (d + 1) / 2
		variance = mean*(d*d-1)/12 + variance*face*face
		mean *= face
	}
	fmt.Printf("%.4f\n", variance)
}
