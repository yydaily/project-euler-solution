package main

import "fmt"

func rectangles(width, height int) int {
	count := width * (width + 1) * height * (height + 1) / 4
	m, M := min(width, height), max(width, height)
	// Sum all tilted sizes, correcting for the m odd numerators.
	return count + m*((2*M-m)*(4*m*m-1)-3)/6
}

func main() {
	total := 0
	for w := 1; w <= 47; w++ {
		for h := 1; h <= 43; h++ {
			total += rectangles(w, h)
		}
	}
	fmt.Println(total)
}
