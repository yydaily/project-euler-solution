package main

import (
	"fmt"
	"math"
)

func solve() float64 {
	target := 50 * math.Sqrt2
	widths := []float64{10, 10, 10, 10, 10, target - 50}
	lo, hi := 0.0, 0.1
	for step := 0; step < 60; step++ {
		mid, offset := (lo+hi)/2, 0.0
		for i, width := range widths {
			s := float64(i+5) * mid
			offset += width * s / math.Sqrt(1-s*s)
		}
		if offset < target {
			lo = mid
		} else {
			hi = mid
		}
	}
	days := 0.0
	for i, width := range widths {
		v := float64(i + 5)
		s := v * lo
		days += width / (v * math.Sqrt(1-s*s))
	}
	return days
}
func main() { fmt.Printf("%.10f\n", solve()) }
