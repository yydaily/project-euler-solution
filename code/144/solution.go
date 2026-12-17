package main

import (
	"fmt"
	"math"
)

func main() {
	x, y := 1.4, -9.6
	dx, dy := x, y-10.1
	hits := 0
	for y <= 0 || math.Abs(x) > 0.01 {
		hits++
		// Reflect the incoming direction across the tangent.
		nx, ny := 4*x, y
		scale := 2 * (dx*nx + dy*ny) / (nx*nx + ny*ny)
		dx -= scale * nx
		dy -= scale * ny

		// The current point is the root t = 0. Take the other root.
		t := -2 * (nx*dx + ny*dy) / (4*dx*dx + dy*dy)
		x += t * dx
		y += t * dy
	}
	fmt.Println(hits)
}
