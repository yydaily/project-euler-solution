package main

import (
	"fmt"
	"math"
)

type fraction struct{ num, den int64 }

func gcd(a, b int64) int64 {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func main() {
	const order = 35
	scale := int64(1)
	var fractions []fraction
	for b := int64(2); b <= order; b++ {
		scale = scale / gcd(scale, b) * b
		for a := int64(1); a < b; a++ {
			if gcd(a, b) == 1 {
				fractions = append(fractions, fraction{a, b})
			}
		}
	}
	// Store scale * (x + y + z) so equality and addition are exact.
	sums := make(map[int64]bool)
	for i, x := range fractions {
		for _, y := range fractions[i:] {
			a, b, d := x.num*y.den, y.num*x.den, x.den*y.den
			xySum := x.num*(scale/x.den) + y.num*(scale/y.den)
			add := func(num, den int64) {
				if num >= den {
					return
				}
				g := gcd(num, den)
				if den/g <= order {
					sums[xySum+(num/g)*(scale/(den/g))] = true
				}
			}
			// Exponents 1, -1, 2, -2 respectively.
			add(a+b, d)
			add(a*b, d*(a+b))
			square := a*a + b*b
			root := int64(math.Sqrt(float64(square)))
			if root*root == square {
				add(root, d)
				add(a*b, d*root)
			}
		}
	}
	var total int64
	for value := range sums {
		total += value
	}
	fmt.Println((total + scale) / gcd(total, scale))
}
