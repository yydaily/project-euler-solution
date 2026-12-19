package main

import (
	"fmt"
	"math"
)

func expected(a, b, p float64) float64 {
	x, y := (1-p)*a, (1-p)*b
	d := math.Sqrt(p*p + 2*p*(x+y) + (x-y)*(x-y))
	return 2 * a / (d * (p + (y - x) + d))
}
func solve(n int) float64 {
	total := 0.0
	for k := 3; k <= n; k++ {
		x := float64(k)
		a := 1 / math.Sqrt(x+3)
		total += expected(a, a+1/(x*x), 1/(x*x*x))
	}
	return total
}
func main() { fmt.Printf("%.4f\n", solve(50)) }
