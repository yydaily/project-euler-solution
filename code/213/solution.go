package main

import "fmt"

func main() {
	const side = 30
	const cells = side * side
	neighbors := make([][]int, cells)
	var groups [2][]int
	for i := range neighbors {
		color := (i/side + i%side) % 2
		groups[color] = append(groups[color], i)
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
			prob := make([]float64, cells)
			color := (r + c) % 2
			prob[r*side+c] = 1
			for step := 0; step < 50; step++ {
				// Each update reads only the opposite color.
				color ^= 1
				for _, i := range groups[color] {
					adj := neighbors[i]
					sum := 0.0
					for _, j := range adj {
						sum += prob[j]
					}
					prob[i] = sum / float64(len(adj))
				}
			}
			empty := 1.0
			for _, i := range groups[color] {
				empty *= 1 - prob[i]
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
