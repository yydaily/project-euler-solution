package main

import (
	"fmt"
	"math"
)

func length(a, b float64) float64 {
	const steps = 512
	const step = 2 * math.Pi / steps
	total := 0.0
	for i := 0; i < steps; i++ {
		s, c := math.Sincos(step * float64(i))
		radius := math.Hypot(a*c, b*s)
		total += a * b * radius / (a*a*s*s + b*b*c*c)
	}
	return step * total
}
func main() { fmt.Printf("%.8f\n", length(1, 4)+length(3, 4)) }
