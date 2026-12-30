package main

import (
	"fmt"
	"math"
)

func below(n int64) int64 {
	limit := n - 1
	root := int64(math.Sqrt(float64(limit)))
	for root*root > limit {
		root--
	}
	for (root+1)*(root+1) <= limit {
		root++
	}
	bound := int64(math.Sqrt(float64(root)))
	composite := make([]bool, bound+1)
	for p := int64(3); p <= bound; p += 2 {
		if !composite[p] {
			for j := p * p; j <= bound; j += 2 * p {
				composite[j] = true
			}
		}
	}
	const block = 1 << 16
	size := (root + 1) / 2
	mu, coeff := make([]int8, block), make([]int8, block)
	product := make([]int32, block)
	var total int64
	for lo := int64(0); lo < size; lo += block {
		length := min(int64(block), size-lo)
		for i := int64(0); i < length; i++ {
			mu[i], coeff[i], product[i] = 1, 1, 1
		}
		// A local index j represents the odd number 2*(lo+j)+1.
		for p := int64(3); p <= bound; p += 2 {
			if composite[p] {
				continue
			}
			var extra int8
			if p%4 == 3 {
				extra = 1
			}
			for j := (p/2 + p - lo%p) % p; j < length; j += p {
				product[j] *= int32(p)
				coeff[j] = -coeff[j] + extra*mu[j]
				mu[j] = -mu[j]
			}
			square := p * p
			for j := (square/2 + square - lo%square) % square; j < length; j += square {
				product[j] *= int32(p)
				coeff[j] = extra * mu[j]
				mu[j] = 0
			}
			cube := square * p
			if cube <= root {
				for j := (cube/2 + cube - lo%cube) % cube; j < length; j += cube {
					coeff[j] = 0
				}
			}
		}
		for j := int64(0); j < length; j++ {
			d := 2*(lo+j) + 1
			value := coeff[j]
			// Unless both coefficients vanished, at most one prime is missing.
			if int64(product[j]) != d {
				value = -value
				if (d/int64(product[j]))%4 == 3 {
					value += mu[j]
				}
			}
			if value != 0 {
				total += int64(value) * ((limit/(d*d) + 3) / 4)
			}
		}
	}
	return total
}
func main() { fmt.Println(below(10000000000000000)) }
