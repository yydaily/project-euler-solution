package main

import (
	"fmt"
	"math"
)

func pairs(x int64) int64 {
	limit := int64(math.Sqrt(float64(x / 2)))
	var total int64
	for a := int64(1); a <= limit; a++ {
		b := int64(math.Sqrt(float64(x - a*a)))
		total += (b - a + 1) / 2
	}
	return total
}
func solve(n int64) int64 {
	limit := int64(math.Sqrt(float64(n / 5)))
	size := limit/2 + 1
	mu := make([]int8, size)
	composite := make([]bool, size)
	for i := range mu {
		mu[i] = 1
	}
	// Index i represents 2*i+1.
	for p := int64(3); p <= limit; p += 2 {
		if composite[p/2] {
			continue
		}
		for i := p / 2; i < size; i += p {
			mu[i] = -mu[i]
			composite[i] = true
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
