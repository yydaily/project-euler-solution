package main

import "fmt"

func main() {
	const limit = 100_000_000
	// Primitive perimeters from (a+b)^2 - 2c^2 = -1.
	previous, perimeter, total := 2, 12, 0
	for perimeter < limit {
		total += (limit - 1) / perimeter
		previous, perimeter = perimeter, 6*perimeter-previous
	}
	fmt.Println(total)
}
