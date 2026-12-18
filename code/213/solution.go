package main

import "fmt"

func main() {
	const side = 30
	const cells = side * side
	neighbors := make([][]int, cells)
	for i := range neighbors {
		if i >= side {
			neighbors[i] = append(neighbors[i], i-side)
		}
		if i+side < cells {
			neighbors[i] = append(neighbors[i], i+side)
		}
		if i%side > 0 {
			neighbors[i] = append(neighbors[i], i-1)
		}
		if i%side < side-1 {
			neighbors[i] = append(neighbors[i], i+1)
		}
	}
	expected := 0.0
	// Reflect into one quadrant, then across its diagonal.
	for r := 0; r < side/2; r++ {
		for c := 0; c <= r; c++ {
			// prob[i] is the chance to reach this target starting from i.
			prob, next := make([]float64, cells), make([]float64, cells)
			prob[r*side+c] = 1
			for step := 0; step < 50; step++ {
				for i, adj := range neighbors {
					sum := 0.0
					for _, j := range adj {
						sum += prob[j]
					}
					next[i] = sum / float64(len(adj))
				}
				prob, next = next, prob
			}
			empty := 1.0
			for _, p := range prob {
				empty *= 1 - p
			}
			if r == c {
				expected += 4 * empty
			} else {
				expected += 8 * empty
			}
		}
	}
	fmt.Printf("%.6f\n", expected)
}
