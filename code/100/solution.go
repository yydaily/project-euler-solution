package main

import "fmt"

func main() {
	// Multiply (2*total - 1) + (2*blue - 1)*sqrt(2) by 3 + 2*sqrt(2).
	blue, total := int64(3), int64(4)
	for total <= 1_000_000_000_000 {
		blue, total = 3*blue+2*total-2, 4*blue+3*total-3
	}
	fmt.Println(blue)
}
