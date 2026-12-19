package main

import (
	"fmt"
	"math"
)

func solve(k, m int) float64 {
	counts := make([][5]float64, k)
	r := 306
	for i := range counts {
		for j := 0; j < m; j++ {
			counts[i][r%5]++
			r = r * r % 10007
		}
	}
	a, b := make([]float64, k), make([]float64, k)
	for {
		err := 0.0
		for i, c := range counts {
			x, y := a[i], a[(i*i+1)%k]
			b[i] = (c[0] + c[1]*x*x + c[2]*a[2*i%k] + c[3]*y*y*y + c[4]*x*a[(i+1)%k]) / float64(m)
			err = max(err, math.Abs(b[i]-a[i]))
		}
		if err < 1e-14 {
			return b[0]
		}
		a, b = b, a
	}
}
func main() { fmt.Printf("%.8f\n", solve(500, 10)) }
