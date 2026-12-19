package main

import (
	"fmt"
	"math"
)

func orderedTriples(x int64) int64 {
	var total int64
	for a := int64(1); a*a*a <= x; a++ {
		y := x / a
		m := int64(math.Sqrt(float64(y)))
		// Sort a <= b <= c. Correct multiplicities for a=b and b=c.
		var count int64
		for b := a; b <= m; b++ {
			count += y/b - b + 1
		}
		total += 6*count - 3*(y/a-a+1) - 3*(m-a+1) + 1
	}
	return total
}

func solve(n int64) int64 {
	root := int64(math.Sqrt(float64(n)))
	mu := make([]int64, root+1)
	composite := make([]bool, root+1)
	for i := range mu {
		mu[i] = 1
	}
	for p := int64(2); p <= root; p++ {
		if composite[p] {
			continue
		}
		for i := p; i <= root; i += p {
			mu[i] = -mu[i]
			if i > p {
				composite[i] = true
			}
		}
		for i := p * p; i <= root; i += p * p {
			mu[i] = 0
		}
	}
	var total int64
	for d := int64(1); d <= root; d++ {
		if mu[d] != 0 {
			total += mu[d] * orderedTriples(n/(d*d))
		}
	}
	return (total + n) / 2 // Each diagonal pair was counted just once.
}

func main() { fmt.Println(solve(1_000_000_000_000)) }
