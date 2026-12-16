package main

import (
	"fmt"
	"math"
	"math/big"
)

func minimalX(D int) *big.Int {
	root := int(math.Sqrt(float64(D)))
	if root*root == D {
		return big.NewInt(0)
	}
	m, d := 0, 1
	previous, current := big.NewInt(0), big.NewInt(1)
	var product big.Int
	for k := 1; ; k++ {
		a := (root + m) / d
		product.SetInt64(int64(a))
		product.Mul(&product, current)
		previous.Add(previous, &product)
		previous, current = current, previous

		m = a*d - m
		d = (D - m*m) / d
		// After k terms, p_k^2 - D*q_k^2 = (-1)^k * d.
		if k%2 == 0 && d == 1 {
			return current
		}
	}
}

func main() {
	best, answer := big.NewInt(0), 0
	for D := 2; D <= 1000; D++ {
		if x := minimalX(D); x.Cmp(best) > 0 {
			best, answer = x, D
		}
	}
	fmt.Println(answer)
}
