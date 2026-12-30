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
	counts := make([]int, n*n+1)
	for u := 1; u <= n; u++ {
		for v := 0; v <= u; v++ {
			if gcd(u, v) != 1 {
				continue
			}
			// Pair opposite lines i and height-i, and swap u and v.
			height, factor := (u+v)*n, 1
			if v > 0 && v < u {
				factor = 2
			}
			for y := 0; y <= n && 2*u*y < height; y++ {
				for x := 0; x <= n && 2*(u*y+v*x) < height; x++ {
					counts[u*y+v*x]++
				}
			}
			below := 0
			for i := 0; 2*i < height; i++ {
				k := counts[i]
				if k >= 2 {
					above := size*size - below - k
					area += float64(factor*(height-2*i)) * (empty[below] - empty[above]) * span[k]
				}
				below += k
				counts[i] = 0
			}
		}
	}
	return area
}
func main() { fmt.Printf("%.5f\n", expected(100)) }
