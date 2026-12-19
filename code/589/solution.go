package main

import (
	"fmt"
)

func expected(m, n int) float64 {
	low, high := n+5, m+5
	width, rhs := high-low+1, high+1
	a := make([][]float64, rhs)
	for d := 0; d < rhs; d++ {
		a[d] = make([]float64, rhs+1)
		a[d][d] = float64(width * width)
		a[d][rhs] = float64(width*width*(low+high)) / 2
		for z := -high; z <= high-d-low; z++ {
			left := max(low, max(low-d, 0)-z)
			right := min(high, high-d-z)
			ways := max(0, right-left+1)
			a[d][max(z, -z)] -= float64(ways)
			if z > 0 {
				a[d][rhs] -= float64(z * ways)
			}
		}
	}
	for k := high; k > 0; k-- {
		for i := 0; i < k; i++ {
			if a[i][k] == 0 {
				continue
			}
			factor := a[i][k] / a[k][k]
			for j := 0; j < k; j++ {
				a[i][j] -= factor * a[k][j]
			}
			a[i][rhs] -= factor * a[k][rhs]
		}
	}
	return a[0][rhs]/a[0][0] - 5
}

func solve(limit int) float64 {
	total := 0.0
	for m := 2; m <= limit; m++ {
		for n := 1; n < m; n++ {
			total += expected(m, n)
		}
	}
	return total
}
func main() { fmt.Printf("%.2f\n", solve(100)) }
