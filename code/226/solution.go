package main

import (
	"fmt"
	"math"
)

func radius(x float64) float64 {
	return math.Sqrt(x * (0.5 - x))
}

// Integral of the circle's vertical half-height from 1/4 to x.
func arc(x float64) float64 {
	return (x-0.25)*radius(x)/2 + math.Asin(4*x-1)/32
}

func area(a, b, left, right float64) float64 {
	width := b - a
	low := math.Min(radius(a), radius(b))
	high := math.Max(radius(a), radius(b))
	bottom := math.Min(left, right)
	top := math.Max(left, right) + width
	if top <= 0.5-high {
		return 0
	}
	if bottom >= 0.5+high {
		return 2 * (arc(b) - arc(a))
	}
	if bottom >= 0.5-low && top <= 0.5+low {
		// The curve is a chord plus a scaled copy of the entire curve.
		return width*(left+right+width-1)/2 + arc(b) - arc(a)
	}
	if width <= 0x1p-36 {
		return 0
	}
	mid := (a + b) / 2
	height := (left + right + width) / 2
	return area(a, mid, left, height) + area(mid, b, height, right)
}

func main() {
	result := area(0, 0.25, 0, 0.5) + area(0.25, 0.5, 0.5, 0.5)
	fmt.Printf("%.8f\n", result)
}
