package main

import (
	"fmt"
)

func solve(n int) float64 {
	weight := 0.0
	for k := 1; k <= n; k++ {
		r, c := (k*k-1)/n, (k*k-1)%n
		weight += 4
		if r == 0 || r == n-1 {
			weight--
		}
		if c == 0 || c == n-1 {
			weight--
		}
	}
	degree := float64(4 * n * (n - 1))
	return ((weight+float64(n))/(degree+float64(n*n)) + weight/degree) / 2
}
func main() { fmt.Printf("%.12f\n", solve(1000)) }
