package main

import (
	"fmt"
	"math"
)

// Volume of a unit-thick coating for a >= b > 0.
func chocolate(a, b float64) float64 {
	if a == b {
		return 4 * math.Pi * (a*a + a + 1.0/3)
	}
	c := math.Sqrt(a*a - b*b)
	area := a*a + a*b*b/c*math.Log((a+c)/b)
	curvature := b + a*a/c*math.Atan(c/b)
	return 2 * math.Pi * (area + curvature + 2.0/3)
}

func main() { fmt.Printf("%.8f\n", chocolate(3, 1)) }
