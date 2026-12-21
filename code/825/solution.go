package main

import (
	"fmt"
	"math"
)

func solve(n int64) float64 {
	r := math.Sqrt(3) - 2
	c := 1 / (1 - r)
	cut := int64(4096)
	if n < cut {
		cut = n
	}
	total, power := 0.0, r
	for i := int64(2); i <= cut; i++ {
		power *= r
		u := r*r + power*power
		v := r * (1 + power*power)
		d := v - u
		total += (d + power*(1+r*r)) / (float64(i)*d - v)
	}
	if n > cut {
		a, b := float64(cut)-c, float64(n)-c
		total += math.Log(b/a) + (1/b-1/a)/2 + (1/(a*a)-1/(b*b))/12
	}
	return total
}

func main() {
	fmt.Printf("%.8f\n", solve(100000000000000))
}
