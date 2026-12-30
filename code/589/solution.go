package main

import (
	"fmt"
)

func expected(m, n int) float64 {
	low, high := n+5, m+5
	width := high - low + 1
	// After halving row zero, a[d][r] stores the symmetric entry (d, d-r).
	a := make([][]float64, high+1)
	rhs := make([]float64, high+1)
	for d := 0; d <= high; d++ {
		a[d] = make([]float64, width)
		t := max(0, width-d)
		rhs[d] = float64(width*width*(low+high))/2 - float64(t*(t*t-1))/6
		for r := 0; r <= d && r < width; r++ {
			j := d - r
			ways := width - d + min(j, low)
			if j > 0 {
				ways += max(0, t-j)
			}
			a[d][r] = -float64(ways)
		}
		a[d][0] += float64(width * width)
	}
	a[0][0] *= 0.5
	rhs[0] *= 0.5

	// Eliminate only the lower triangle inside the band.
	for k := high; k > 0; k-- {
		size := min(k+1, width)
		for r := 1; r < size; r++ {
			i := k - r
			factor := a[k][r] / a[k][0]
			for j := 0; j < size-r; j++ {
				a[i][j] -= factor * a[k][r+j]
			}
			rhs[i] -= factor * rhs[k]
		}
	}
	return rhs[0]/a[0][0] - 5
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
