package main

import (
	"fmt"
)

func solve(n int) float64 {
	mu := make([]int, n+1)
	mu[1] = 1
	total := 0.0
	for d := 1; d <= n; d++ {
		if mu[d] == 0 {
			continue
		}
		for j := 2 * d; j <= n; j += d {
			mu[j] -= mu[d]
		}
		m := n / d
		tail, sum := 0.0, 0.0
		for j := 1; j <= m; j++ {
			tail += 1 / float64(m+1-j)
			sum += tail / float64(j*j)
		}
		total += float64(mu[d]) * sum / float64(d*d*d)
	}
	return total / 2
}

func main() {
	fmt.Printf("%.13f\n", solve(10000))
}
