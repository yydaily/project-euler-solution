package main

import (
	"fmt"
	"math"
)

func solve(n int) int64 {
	var total int64
	for s := 5; s <= n-11; s++ {
		for p := 5; 2*p < n-s; p++ {
			b := float64(s + p)
			for q := p + 1; q <= n-s-p; q++ {
				a := float64(s + q)
				d := float64(p+q) - 2*math.Pi
				delta := a*a - b*b
				alpha := math.Acos((delta + d*d) / (2 * a * d))
				gamma := math.Acos((delta - d*d) / (2 * b * d))
				total += int64((a*alpha + b*gamma) / math.Pi)
			}
		}
	}
	return total
}
func main() { fmt.Println(solve(500)) }
