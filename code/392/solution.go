package main

import (
	"fmt"
	"math"
)

func quadrant(x float64, count int) (float64, float64) {
	prev, height, sum := 0., 1., 0.
	for i := 0; i < count; i++ {
		if x >= 1 {
			return x, 0
		}
		sum += (x - prev) * height
		y := math.Sqrt((1 - x) * (1 + x))
		step := y * (x - prev) * (x + prev) / (x * (height + y))
		prev, x, height = x, x+step, y
	}
	return x, sum + (1-prev)*height
}

func area(n int) float64 {
	lo, hi := 0., 1.
	for i := 0; i < 60; i++ {
		mid := (lo + hi) / 2
		if end, _ := quadrant(mid, n/2); end < 1 {
			lo = mid
		} else {
			hi = mid
		}
	}
	_, sum := quadrant(lo, n/2)
	return 4 * sum
}

func main() { fmt.Printf("%.10f\n", area(400)) }
