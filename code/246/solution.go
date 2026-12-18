package main

import "fmt"

const a int64 = 7500 * 7500
const b int64 = a - 5000*5000

func insideOuter(x, y int64) bool {
	// Fill in the ellipse so the outer boundary is monotone.
	trace := x*x + y*y - a - b
	det := b*x*x + a*y*y - a*b
	return trace <= 0 || trace*trace < 4*det
}

func main() {
	var outer, inner, total int64 = 3 * 7500, 7500, 0
	for x := int64(0); ; x++ {
		for outer >= 0 && !insideOuter(x, outer) {
			outer--
		}
		if outer < 0 {
			break
		}
		for inner >= 0 && b*x*x+a*inner*inner > a*b {
			inner--
		}
		height := 2*outer + 1
		if inner >= 0 {
			height -= 2*inner + 1
		}
		total += height
		if x != 0 {
			total += height
		}
	}
	fmt.Println(total)
}
