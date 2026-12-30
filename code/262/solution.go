package main

import (
	"fmt"
	"math"
)

func base(x, y float64) float64 { return 5000 - 0.005*(x*x+x*y+y*y) + 12.5*(x+y) }

// Outer branch, extended across the ridge to give a convex obstacle.
func height(x, y float64) float64 {
	q := ((x-750)*(x-750)+(y-750)*(y-750))*1e-6 - 0.425
	return base(x, y) * math.Exp(-q)
}

func dx(x, y float64) float64 {
	return 12.5 - 0.005*(2*x+y) - 2e-6*(x-750)*base(x, y)
}

func boundary(angle, level float64) (float64, float64) {
	u, v := math.Cos(angle), math.Sin(angle)
	lo, hi := 0.0, 1600.0
	for i := 0; i < 45; i++ {
		r := (lo + hi) / 2
		if height(750+r*u, 750+r*v) > level {
			lo = r
		} else {
			hi = r
		}
	}
	return 750 + lo*u, 750 + lo*v
}

func tangent(endpoint, level float64) float64 {
	lo, hi := -3*math.Pi/4, math.Pi/4
	for i := 0; i < 55; i++ {
		angle := (lo + hi) / 2
		x, y := boundary(angle, level)
		dot := (endpoint-x)*dx(x, y) + (endpoint-y)*dx(y, x)
		if (dot < 0) == (endpoint == 200) {
			lo = angle
		} else {
			hi = angle
		}
	}
	return lo
}

func main() {
	lo, hi := 0.0, 1600.0
	for i := 0; i < 60; i++ {
		x := (lo + hi) / 2
		if dx(x, 0) > 0 {
			lo = x
		} else {
			hi = x
		}
	}
	level := height(lo, 0)
	start, end := tangent(200, level), tangent(1400, level)
	x, y := boundary(start, level)
	length := math.Hypot(x-200, y-200)
	const steps = 128
	for i := 1; i <= steps; i++ {
		// Two half chords remove the leading error of a full chord.
		a, b := boundary(start+(end-start)*(float64(i)-0.5)/steps, level)
		u, v := boundary(start+(end-start)*float64(i)/steps, level)
		halves := math.Hypot(x-a, y-b) + math.Hypot(a-u, b-v)
		length += (4*halves - math.Hypot(x-u, y-v)) / 3
		x, y = u, v
	}
	length += math.Hypot(x-1400, y-1400)
	fmt.Printf("%.3f\n", length)
}
