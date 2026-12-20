package main

import (
	"fmt"
)

func solve(n int64, p float64) float64 {
	if p > 0.5 {
		p = 1 - p
	}
	q, deficit := 1-p, 0.0
	if 4*float64(n)*(0.5-p)*(0.5-p) < 40 {
		// Probability of the weaker side winning by one point.
		prob := p
		for i := int64(1); i < n; i++ {
			prob *= 2 * p * q * float64(2*i-1) / float64(i)
		}
		for j := n - 1; j >= 0; j-- {
			deficit += float64(n-j) * prob
			if j > 0 {
				prob *= float64(j) / (float64(n+j-1) * q)
			}
		}
	}
	denom := q * float64(2*n+1)
	return (denom - float64(n) + deficit) / denom
}
func main() { fmt.Printf("%.10f\n", solve(100_000_000_000, 0.4999)) }
