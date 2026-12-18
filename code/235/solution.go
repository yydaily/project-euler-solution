package main

import (
	"fmt"
	"math"
)

func solve() float64 {
	low, high := 1.001, 1.003
	for i := 0; i < 45; i++ {
		r := (low + high) / 2
		x := r - 1
		// (s(5000) + 6*10^11) * (r - 1)^2
		value := 6e11*x*x - 3 - 900*x + (3-14100*x)*math.Pow(r, 5000)
		if value > 0 {
			low = r
		} else {
			high = r
		}
	}
	return (low + high) / 2
}

func main() { fmt.Printf("%.12f\n", solve()) }
