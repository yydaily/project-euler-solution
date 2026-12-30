package main

import (
	"fmt"
	"math"
)

func width(a, angle float64) float64 {
	h, v := math.Sqrt(1-(a-0.5)*(a-0.5)), math.Sqrt(1-a*a)
	s, c := math.Sincos(angle)
	x := [5]float64{-a, -0.5, 0.5, a, 0}
	y := [5]float64{h, 0, 0, h, h - v}
	right, top := -10.0, 10.0
	for i := range x {
		x[i], y[i] = c*x[i]-s*y[i], s*x[i]+c*y[i]
		right = max(right, x[i])
		top = min(top, y[i])
	}
	best := 0.0
	for i := range x {
		j := (i + 1) % 5
		u, w := right-x[i], y[i]-top
		p, q := right-x[j], y[j]-top
		best = max(best, min(u, w))
		if (u-w)*(p-q) < 0 {
			best = max(best, (u*q-w*p)/(u-w-p+q))
		}
	}
	return best
}
func maximize(f func(float64) float64, lo, hi float64, parts int) float64 {
	step := (hi - lo) / float64(parts)
	values := make([]float64, parts+1)
	best := 0.0
	for i := range values {
		values[i] = f(lo + float64(i)*step)
		best = max(best, values[i])
	}
	for i := 1; i < parts; i++ {
		if values[i] < max(values[i-1], values[i+1]) {
			continue
		}
		a, b := lo+float64(i-1)*step, lo+float64(i+1)*step
		r := (math.Sqrt(5) - 1) / 2
		u, v := b-r*(b-a), a+r*(b-a)
		fu, fv := f(u), f(v)
		for j := 0; j < 64; j++ {
			if fu < fv {
				a, u, fu = u, v, fv
				v = a + r*(b-a)
				fv = f(v)
			} else {
				b, v, fv = v, u, fu
				u = b - r*(b-a)
				fu = f(u)
			}
		}
		best = max(best, f((a+b)/2))
	}
	return best
}
func area(a float64) float64 {
	h, v := math.Sqrt(1-(a-0.5)*(a-0.5)), math.Sqrt(1-a*a)
	w := max(h, maximize(func(t float64) float64 { return width(a, t) }, 0, math.Pi/4, 90))
	return ((a+0.5)*h - a*v) / (w * w)
}
func main() { fmt.Printf("%.10f\n", maximize(area, 0.75, 1, 100)) }
