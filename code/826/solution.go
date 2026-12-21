package main

import (
	"fmt"
)

func solve(limit int) float64 {
	composite := make([]bool, limit)
	for p := 2; p*p < limit; p++ {
		if composite[p] {
			continue
		}
		for j := p * p; j < limit; j += p {
			composite[j] = true
		}
	}
	sum, count := 0.0, 0
	for p := 3; p < limit; p += 2 {
		if !composite[p] {
			sum += 1 / float64(p+1)
			count++
		}
	}
	return (7 + 8*sum/float64(count)) / 18
}

func main() {
	fmt.Printf("%.10f\n", solve(1000000))
}
