package main

import "fmt"

func expected(n int) float64 {
	// At k=floor(t/2) keep V(k) and its left and right increments.
	value, left, right, central := 0.0, 0.0, 1.0, 1.0
	for t := 2; t <= 2*n; t++ {
		k := float64(t / 2)
		var oldRight, ratio float64
		if t%2 == 0 {
			value += right
			left = right
			oldRight = right * (k - 1) / k
			central *= (2*k - 1) / (2 * k)
			ratio = 2 * central
		} else {
			oldRight = right
			ratio = 2 * central / (1 + central)
		}
		right = (float64(t) - value) * ratio
		// Check both slopes at the junction with the continuation line.
		if oldRight > right+1e-10 || right > left*(float64(t)-k)/k+1e-10 {
			panic("invalid stopping boundary")
		}
	}
	// One sheep must bleat before the first removal.
	return value + (right-left)/2
}

func main() { fmt.Printf("%.6f\n", expected(10000)) }
