package main

import (
	"fmt"
	"math"
)

func decay(h float64) float64 {
	lo, hi := 0.0, 1.0
	for i := 0; i < 60; i++ {
		t := (lo + hi) / 2
		if math.Cosh(7*t/2)*math.Cos(h/2) < -math.Cos(7*h/2)*math.Cosh(t/2) {
			lo = t
		} else {
			hi = t
		}
	}
	return (lo + hi) / 2
}

func sector(a, b, c float64) float64 {
	return a * a * math.Asin(math.Sqrt(b*c/((a+b)*(a+c))))
}

func gap(a, b, c float64) float64 {
	return math.Sqrt(a*b*c*(a+b+c)) - sector(a, b, c) - sector(b, c, a) - sector(c, a, b)
}

func solve() float64 {
	lo, hi := math.Pi/4, 4*math.Pi/15
	for i := 0; i < 60; i++ {
		h := (lo + hi) / 2
		t := decay(h)
		if math.Cosh(4*t)*math.Cos(7*h/2) > math.Cosh(7*t/2)*math.Cos(4*h) {
			lo = h
		} else {
			hi = h
		}
	}
	q := math.Exp(-decay((lo + hi) / 2))
	return (gap(1, q, math.Pow(q, 8)) + gap(1, math.Pow(q, 7), math.Pow(q, 8))) / (1 - q*q)
}

func main() {
	fmt.Printf("%.10f\n", solve())
}
