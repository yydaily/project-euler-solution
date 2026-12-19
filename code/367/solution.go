package main

import (
	"fmt"
	"math"
)

func sumShapes(n, left, largest int, rows []int) float64 {
	if left > 0 {
		sum := 0.0
		if largest > left {
			largest = left
		}
		for k := largest; k > 0; k-- {
			sum += sumShapes(n, left-k, k, append(rows, k))
		}
		return sum
	}
	if len(rows) == 1 {
		return 0
	} // Stationary eigenvalue.
	hooks, first, second := 1, 0, 0
	for i, width := range rows {
		for j := 0; j < width; j++ {
			hook := width - j
			for _, w := range rows[i+1:] {
				if w > j {
					hook++
				}
			}
			hooks *= hook
			first += j - i
			second += (j - i) * (j - i)
		}
	}
	fact := 1
	for i := 2; i <= n; i++ {
		fact *= i
	}
	dim, triples := fact/hooks, n*(n-1)*(n-2)/6
	// gap = 6 * triples * (1 - eigenvalue), with multiplicity dim^2.
	gap := 5*triples - (n-2)*first - second + n*(n-1)/2
	return float64(6*triples) * float64(dim) * float64(dim) / float64(gap)
}

func main() { fmt.Printf("%.0f\n", math.Round(sumShapes(11, 11, 11, nil))) }
