package main

import (
	"fmt"
)

func solve(n int) float64 {
	prob := make([]float64, 2*n)
	prob[0] = 1
	for m := 1; m < 2*n; m++ {
		for k := m - 1; k >= 0; k-- {
			v := float64(k+1) * prob[k]
			if k > 0 {
				v += float64(m-k) * prob[k-1]
			}
			prob[k] = v / float64(m)
		}
	}
	return prob[n-1]
}

func main() {
	fmt.Printf("%.10f\n", solve(80))
}
