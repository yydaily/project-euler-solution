package main

import (
	"fmt"
	"math"
)

func main() {
	const intervals = 256
	radius := 6.0
	slope := math.Tan(40 * math.Pi / 180)
	step := math.Pi / (2 * intervals)
	var sine2 [intervals + 1]float64
	for i := range sine2 {
		s := math.Sin(float64(i) * step)
		sine2[i] = s * s
	}
	scale := radius * radius * radius * slope
	total := 0.0
	for k := math.Ceil(math.Sqrt(2 * math.Pi * scale / 3)); k*k <= 32*scale/9; k++ {
		lo, hi := 0.0, radius
		for j := 0; j < 50; j++ {
			x := (lo + hi) / 2
			sum := 0.0
			for i, s := range sine2 {
				w := 2 + 2*(i%2)
				if i == 0 || i == intervals {
					w = 1
				}
				u := radius*radius - x*x*s
				sum += float64(w) * math.Sqrt(u) * (u + 3*x*x*(1-s))
			}
			if 4*slope*step*sum/9 < k*k {
				lo = x
			} else {
				hi = x
			}
		}
		total += (lo + hi) / 2
	}
	fmt.Printf("%.9f\n", total)
}
