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
	size := (root + 1) / 2
	mu, coeff := make([]int8, size), make([]int8, size)
	for i := range mu {
		mu[i] = 2
		coeff[i] = 1
	}
	mu[0] = 1
	for i := int64(1); i < size; i++ {
		if mu[i] != 2 {
			continue
		}
		p := 2*i + 1
		var extra int8
		if p%4 == 3 {
			extra = 1
		}
		for j := i; j < size; j += p {
			prev := mu[j]
			if prev == 2 {
				prev = 1
			}
			coeff[j] = -coeff[j] + extra*prev
			mu[j] = -prev
		}
		if p*p <= root {
			for j := p * p / 2; j < size; j += p * p {
				coeff[j] = extra * mu[j]
				mu[j] = 0
			}
			if p*p*p <= root {
				for j := p * p * p / 2; j < size; j += p * p * p {
					coeff[j] = 0
				}
			}
		}
	}
	var total int64
	for i, c := range coeff {
		if c != 0 {
			d := int64(2*i + 1)
			total += int64(c) * ((limit/(d*d) + 3) / 4)
		}
	}
	return total
}
func main() { fmt.Println(below(10000000000000000)) }
