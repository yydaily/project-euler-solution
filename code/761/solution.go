package main

import (
	"fmt"
	"math"
)

func speed(n int) float64 {
	a := math.Pi / float64(n)
	t := math.Tan(a)
	k := 1
	for math.Sin(float64(k+1)*a) < float64(n+k+1)*t*math.Cos(float64(k+1)*a) {
		k++
	}
	b := float64(n+k) * t
	c := 1 - b/math.Tan(float64(k)*a)
	u := (b + math.Sqrt(b*b-4*c)) / 2
	return math.Hypot(1, u)
}
func main() { fmt.Printf("%.8f\n", speed(6)) }
