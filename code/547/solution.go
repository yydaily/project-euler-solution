package main

import (
	"fmt"
	"math"
)

func integral(a, b float64) float64 {
	x, y, r := a*a, b*b, math.Hypot(a, b)
	v := a*x*x + b*y*y + r*(3*x*y-x*x-y*y)
	return (v + 2.5*(a*y*y*math.Asinh(a/b)+b*x*x*math.Asinh(b/a))) / 15
}
func solve(n int) float64 {
	p := make([][]float64, n+1)
	for i := range p {
		p[i] = make([]float64, n+1)
	}
	for i := 1; i <= n; i++ {
		for j := 1; j <= n; j++ {
			p[i][j] = integral(float64(i), float64(j)) + p[i-1][j] + p[i][j-1] - p[i-1][j-1]
		}
	}
	rect := func(a, b, w, h int) float64 { return p[a+w][b+h] - p[a+w][b] - p[a][b+h] + p[a][b] }
	full, total := integral(float64(n), float64(n)), 0.0
	for x := 1; x < n-1; x++ {
		for y := 1; y < n-1; y++ {
			w, h := n-x-1, n-y-1
			cross := rect(x, y, w, h) - rect(x, 0, w, h) - rect(0, y, w, h) + rect(0, 0, w, h)
			area := float64(n*n - x*y)
			total += (float64(w*h)*(full+integral(float64(x), float64(y))) - 2*cross) / (area * area)
		}
	}
	return total
}
func main() { fmt.Printf("%.4f\n", solve(40)) }
