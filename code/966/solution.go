package main

import (
	"fmt"
	"math"
)

func clipped(t, d, length, r2 float64) float64 {
	if r2 <= d*d {
		return 0
	}
	half := math.Sqrt(r2 - d*d)
	return math.Max(0, math.Min(length, t+half)-math.Max(0, t-half)) / length
}
func correction(t, d, length, r2 float64) float64 {
	half := math.Sqrt(math.Max(0, r2-d*d))
	lo, hi := math.Max(-t, -half), math.Min(length-t, half)
	if lo >= hi {
		return 0
	}
	angle := math.Atan2(hi, d) - math.Atan2(lo, d)
	return (d*(hi-lo) - r2*angle) / 2
}
func area(a, b, c float64) float64 {
	u := (b*b + c*c - a*a) / (2 * c)
	v := c - u
	h := math.Sqrt(b*b - u*u)
	r2 := c * h / (2 * math.Pi)
	bottom, top := 0.0, h
	var x, y float64
	for j := 0; j < 40; j++ {
		y = (bottom + top) / 2
		lo, hi := 0.0, c
		var left, right float64
		for i := 0; i < 40; i++ {
			x = (lo + hi) / 2
			left = clipped((u*x+h*y)/b, (h*x-u*y)/b, b, r2)
			right = clipped((v*(c-x)+h*y)/a, (h*(c-x)-v*y)/a, a, r2)
			if left > right || (left == right && x < u) {
				lo = x
			} else {
				hi = x
			}
		}
		if c*clipped(x, y, c, r2) > u*left+v*right {
			bottom = y
		} else {
			top = y
		}
	}
	return c*h/2 + correction(x, y, c, r2) +
		correction((u*x+h*y)/b, (h*x-u*y)/b, b, r2) +
		correction((v*(c-x)+h*y)/a, (h*(c-x)-v*y)/a, a, r2)
}
func solve(limit int) float64 {
	total := 0.0
	for a := 1; 3*a <= limit; a++ {
		for b := a; a+2*b <= limit; b++ {
			for c := b; c < a+b && a+b+c <= limit; c++ {
				total += area(float64(a), float64(b), float64(c))
			}
		}
	}
	return total
}

func main() {
	fmt.Printf("%.2f\n", solve(200))
}
