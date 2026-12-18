package main

import (
	"fmt"
	"math"
)

func fill(a, b, c, opposite float64, depth int) float64 {
	// The two curvatures tangent to a, b and c sum to 2*(a+b+c).
	k := 2*(a+b+c) - opposite
	area := 1 / (k * k)
	if depth == 1 {
		return area
	}
	first := fill(a, b, k, c, depth-1)
	if a == b && b == c {
		return area + 3*first
	}
	second := fill(a, c, k, b, depth-1)
	if a == b {
		return area + first + 2*second
	}
	return area + first + second + fill(b, c, k, a, depth-1)
}

func main() {
	outer := 3 - 2*math.Sqrt(3)
	centre := fill(1, 1, 1, outer, 10)
	edge := fill(1, 1, outer, 1, 10)
	uncovered := 1 - (3+centre+3*edge)*outer*outer
	fmt.Printf("%.8f\n", uncovered)
}
