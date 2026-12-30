package main

import (
	"fmt"
	"math"
	"math/bits"
)

func denominator(n, root int64) int64 {
	const limit = 1000000000000
	// The current continued fraction tail is (sqrt(n) + m) / d.
	m, d, a := int64(0), int64(1), root
	previous, q := int64(1), int64(0)
	for a*q+previous <= limit {
		previous, q = q, a*q+previous
		m = d*a - m
		d = (n - m*m) / d
		a = (root + m) / d
	}

	t := (limit - previous) / q
	// The tail is strictly between a and a + 1, and previous / q <= 1.
	if 2*t < a {
		return q
	}
	if 2*t > a {
		return t*q + previous
	}
	// Compare bound^2 with n*q^2 using the high and low words of each product.
	bound := (2*t*d-m)*q + d*previous
	if bound > 0 {
		hi, lo := bits.Mul64(uint64(bound), uint64(bound))
		otherHi, otherLo := bits.Mul64(uint64(n*q), uint64(q))
		if hi > otherHi || hi == otherHi && lo > otherLo {
			return t*q + previous
		}
	}
	return q
}

func main() {
	var sum int64
	for n := int64(2); n <= 100000; n++ {
		root := int64(math.Sqrt(float64(n)))
		if root*root != n {
			sum += denominator(n, root)
		}
	}
	fmt.Println(sum)
}
