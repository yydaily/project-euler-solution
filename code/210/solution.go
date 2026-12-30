package main

import "fmt"

func main() {
	const r int64 = 1_000_000_000
	const h = r / 8
	const limit = 2*h*h - 1
	// Scan from the diagonal to the axis. The upper bound rises by at most one.
	y, octant := h, int64(0)
	for x := h - 1; x >= 0; x-- {
		if x*x+(y+1)*(y+1) <= limit {
			y++
		}
		if x > 0 {
			octant += y - x
		}
	}
	disk := 8*octant + 4*y + 4*(h-1) + 1

	atO := r * r
	atC := r * r / 2
	atB := disk - (2*h - 1) // Exclude the open segment OC.
	fmt.Println(atO + atC + atB)
}
