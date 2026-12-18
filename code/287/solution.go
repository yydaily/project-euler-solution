package main

import (
	"fmt"
	"math"
)

func length(n int) int64 {
	radius := int64(1) << (n - 1)
	square := radius * radius
	splits := int64(1)
	for side := int64(2); side <= radius; side *= 2 {
		blocks := radius / side
		for start := int64(0); start < radius; start += side {
			for x := start; x <= start+1; x++ {
				last := x + side - 1
				near := int64(math.Sqrt(float64(square - x*x)))
				far := int64(math.Sqrt(float64(square - last*last)))
				// Rows containing black pixels minus completely black rows.
				splits += min(blocks, near/side+1) + (near+side-1)/side
				splits -= far/side + (far+1)/side
			}
		}
	}
	return 7*splits + 2
}

func main() { fmt.Println(length(24)) }
