package main

import (
	"fmt"
	"math"
)

func probability(a, b float64) float64 {
	c := math.Hypot(a, b)
	meanA := (a / b) * math.Log(c/a)
	meanB := (b / a) * math.Log(c/b)
	return (math.Pi - meanA - meanB) / (2 * math.Pi)
}
func main() { fmt.Printf("%.10f\n", probability(30, 40)) }
