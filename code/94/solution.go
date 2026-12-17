package main

import "fmt"

func main() {
	const limit = 1_000_000_000
	// x^2 - 3y^2 = 4. The first nondegenerate solution gives sides 5, 5, 6.
	var x, y, total int64 = 14, 8, 0
	for {
		delta := int64(-1)
		if x%3 == 2 {
			delta = 1
		}
		perimeter := x + 2*delta
		if perimeter > limit {
			break
		}
		total += perimeter
		x, y = 2*x+3*y, x+2*y
	}
	fmt.Println(total)
}
