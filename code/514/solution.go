package main

import (
	"fmt"
)

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func expected(n int) float64 {
	size := n + 1
	empty, span := make([]float64, size*size+1), make([]float64, size+1)
	empty[0] = 1
	for i := 1; i < len(empty); i++ {
		empty[i] = empty[i-1] * float64(n) / float64(size)
	}
	for k := 2; k <= size; k++ {
		for j := 1; j < k; j++ {
			span[k] += (1 - empty[j]) * (1 - empty[k-j])
		}
	}
	area := 0.0
	counts := make([]int, 2*n*n+1)
	for u := 1; u <= n; u++ {
		for v := 0; v <= n; v++ {
			if gcd(u, v) != 1 {
				continue
			}
			// Parallel lines in order from the supporting side.
			for y := 0; y <= n; y++ {
				for x := 0; x <= n; x++ {
					counts[u*y+v*(n-x)]++
				}
			}
			below := 0
			for i := 0; i <= (u+v)*n; i++ {
				k := counts[i]
				if k >= 2 {
					area += float64((u+v)*n-2*i) * empty[below] * span[k]
				}
				below += k
				counts[i] = 0
			}
		}
	}
	return area
}
func main() { fmt.Printf("%.5f\n", expected(100)) }
