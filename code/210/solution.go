package main

import "fmt"

func main() {
	const r int64 = 1_000_000_000
	const h = r / 8
	const limit = 2*h*h - 1
	// The largest allowed y decreases as x increases.
	y := 2 * h
	for y*y > limit {
		y--
	}
	disk := 1 + 4*y + 4*(h-1) // Center, axes and diagonals.
	for x := int64(1); x < h; x++ {
		for x*x+y*y > limit {
			y--
		}
		disk += 8 * (y - x)
	}
	atO := r * r
	atC := r * r / 2
	atB := disk - (2*h - 1) // Exclude the open segment OC.
	fmt.Println(atO + atC + atB)
}
