package main

import "fmt"

func main() {
	const perimeter int64 = 1000
	for a := int64(1); 3*a < perimeter; a++ {
		// Substitute c = perimeter - a - b into a^2 + b^2 = c^2 and solve for b.
		numerator := perimeter * (perimeter - 2*a)
		denominator := 2 * (perimeter - a)
		if numerator%denominator != 0 {
			continue
		}

		b := numerator / denominator
		c := perimeter - a - b
		if a < b && b < c {
			fmt.Println(a * b * c)
			return
		}
	}
}
