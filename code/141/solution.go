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

func main() {
	const limit = 1_000_000_000_000
	squares := make(map[int64]bool)
	for a := int64(2); a*a*a+1 < limit; a++ {
		cube := a * a * a
		for b := int64(1); b < a && cube*b+b*b < limit; b++ {
			if gcd(a, b) != 1 {
				continue
			}
			// The progression is c*b^2, c*a*b, c*a^2.
			for c := int64(1); ; c++ {
				n := c * (cube*b*c + b*b)
				if n >= limit {
					break
				}
				root := int64(math.Sqrt(float64(n)))
				if root*root == n {
					squares[n] = true
				}
			}
		}
	}
	var total int64
	for n := range squares {
		total += n
	}
	fmt.Println(total)
}
