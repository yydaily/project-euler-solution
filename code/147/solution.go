package main

import "fmt"

func rectangles(width, height int) int {
	count := width * (width + 1) * height * (height + 1) / 4
	// In doubled coordinates a tilted rectangle has a square bounding box.
	for s := 2; s <= 2*min(width, height); s++ {
		positions := (2*width - s + 1) * (2*height - s + 1)
		count += (s - 1) * positions / 2
	}
	return count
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
