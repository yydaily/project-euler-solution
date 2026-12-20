package main

import (
	"fmt"
	"math"
)

func gcd(a, b int64) int64 {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func distance(a, b, c float64) float64 {
	product := a * b * c
	h := product * (a + b + c)
	u := a*b + b*c + c*a
	radius := product / (u + 2*math.Sqrt(h))
	return radius * math.Sqrt((u*u-3*h)/h)
}
func solve(limit int64) float64 {
	total, count := 0.0, 0
	for a := int64(1); a < limit-1; a++ {
		for b := a + 1; b < limit; b++ {
			g := gcd(a, b)
			for c := b + 1; c <= limit; c++ {
				if gcd(g, c) != 1 {
					continue
				}
				total += distance(float64(a), float64(b), float64(c))
				count++
			}
		}
	}
	return total / float64(count)
}
func main() { fmt.Printf("%.8f\n", solve(100)) }
