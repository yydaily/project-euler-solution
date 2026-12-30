package main

import (
	"fmt"
	"math"
)

func pairs(x int64) int64 {
	limit := int64(math.Sqrt(float64(x)))
	var total int64
	for a := int64(2); a <= limit; a += 2 {
		b := int64(math.Sqrt(float64(x - a*a)))
		total += (b + 1) / 2
	}
	return total
}
func solve(n int64) int64 {
	limit := int64(math.Sqrt(float64(n / 5)))
	size := limit/2 + 1
	mu := make([]int8, size)
	// 2 is the unvisited marker, distinct from every Mobius value.
	for i := range mu {
		mu[i] = 2
	}
	mu[0] = 1
	// Index i represents 2*i+1.
	for p := int64(3); p <= limit; p += 2 {
		if mu[p/2] != 2 {
			continue
		}
		for i := p / 2; i < size; i += p {
			if mu[i] == 2 {
				mu[i] = -1
			} else {
				mu[i] = -mu[i]
			}
		}
		for i := p * p / 2; i < size; i += p * p {
			mu[i] = 0
		}
	}
	var total, last, count int64
	for d := int64(1); d <= limit; d += 2 {
		if mu[d/2] == 0 {
			continue
		}
		x := n / (d * d)
		if x != last {
			last, count = x, pairs(x)
		}
		total += int64(mu[d/2]) * count
	}
	return total
}
func main() { fmt.Println(solve(3141592653589793)) }
