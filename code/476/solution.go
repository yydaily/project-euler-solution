package main

import (
	"fmt"
	"math"
)

func solve(n int) float64 {
	var sum, correction float64
	count := 0
	for a := 1; 2*a <= n; a++ {
		for b := a; a+b <= n; b++ {
			group := 0.0
			for c := b; c < a+b; c++ {
				s := float64(a+b+c) * 0.5
				x, y, z := s-float64(a), s-float64(b), s-float64(c)
				r2 := x * y * z / s
				u, v := math.Sqrt(y*z/float64(b*c)), math.Sqrt(x*z/float64(a*c))
				first, second := (1-u)/(1+u), (1-v)/(1+v)
				third := max(first*first, second)
				group += r2 * (1 + first*first + third*third)
			}
			// Compensate when accumulating rows of different magnitudes.
			add := group - correction
			next := sum + add
			correction = (next - sum) - add
			sum = next
			count += a
		}
	}
	return math.Pi * sum / float64(count)
}
func main() { fmt.Printf("%.5f\n", solve(1803)) }
