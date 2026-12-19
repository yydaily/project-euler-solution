package main

import (
	"fmt"
	"math"
)

func density(limit, k int) float64 {
	composite := make([]bool, limit+1)
	d := make([]float64, k+1)
	d[0] = 6 / (math.Pi * math.Pi)
	for p := 2; p <= limit; p++ {
		if composite[p] {
			continue
		}
		if p <= limit/p {
			for i := p * p; i <= limit; i += p {
				composite[i] = true
			}
		}
		w := 1 / (float64(p)*float64(p) - 1)
		for j := k; j > 0; j-- {
			d[j] += d[j-1] * w
		}
	}
	return d[k]
}
func main() { fmt.Printf("%.4e\n", density(10000000, 7)) }
