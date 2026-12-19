package main

import (
	"fmt"
)

func solve(n, length int) float64 {
	local, race := make([]float64, n+1), make([]float64, n+1)
	local[0], race[0] = 1, 1
	for size := 1; size <= n; size++ {
		for kind, table := range [][]float64{local, race} {
			first := 40 * size
			if kind == 1 {
				first = length - 40*(n-size)
			}
			sum := 0.0
			for i := 0; i < size; i++ {
				term := float64(first-40*i) * local[i] * table[size-1-i]
				if i%2 == 0 {
					sum += term
				} else {
					sum -= term
				}
			}
			table[size] = sum / float64(size*(first-20*(size-1)))
		}
	}
	return (1 + race[n]) / 2
}
func main() { fmt.Printf("%.10f\n", solve(13, 1800)) }
