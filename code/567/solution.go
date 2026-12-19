package main

import (
	"fmt"
	"math"
)

func harmonic(n int) float64 {
	if n < 100 {
		h := 0.0
		for i := 1; i <= n; i++ {
			h += 1 / float64(i)
		}
		return h
	}
	x := 1 / float64(n)
	return math.Log(float64(n)) + 0.57721566490153286 + x/2 - x*x/12 + x*x*x*x/120
}

func solve(m int) float64 {
	end, correction := 0.0, 0.0
	for i := max(1, m-63); i <= m; i++ {
		end = end/2 + (2-math.Ldexp(1, -i))/float64(i)
	}
	for i := 1; i <= min(m, 64); i++ {
		correction += math.Ldexp(1, -i) / float64(i)
	}
	return 4*harmonic(m) - 2*correction - end
}
func main() { fmt.Printf("%.8f\n", solve(123456789)) }
