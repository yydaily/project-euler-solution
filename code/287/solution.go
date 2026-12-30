package main

import (
	"fmt"
	"math"
)

func length(n int) int64 {
	radius := int64(1) << (n - 1)
	square := radius * radius
	diag := int64(math.Sqrt(float64(square / 2)))
	// Root plus the 2*radius - 1 mixed 2-by-2 blocks, when present.
	splits := int64(1)
	if n >= 2 {
		splits = 2 * radius
	}
	for side := int64(4); side <= radius; side *= 2 {
		height := func(x int64) int64 { return int64(math.Sqrt(float64(square - x*x))) }
		near := func(h int64) int64 {
			return min(radius/side, h/side+1) + (h+side-1)/side
		}
		far := func(h int64) int64 { return h/side + (h+1)/side }

		// Count corner pairs with x <= diag. Multiples of side share one height.
		var low int64
		for x := int64(0); x <= diag; x += side {
			h := height(x)
			low += near(h)
			if x != 0 {
				low -= far(h)
			}
			if x+1 <= diag {
				low += near(height(x + 1))
			}
			if x+side-1 <= diag {
				low -= far(height(x + side - 1))
			}
		}
		// Reflect across the diagonal and remove the doubly counted squares.
		a, b := near(diag), far(diag)
		splits += 2*low - a*a + b*b
	}
	return 7*splits + 2
}

func main() { fmt.Println(length(24)) }
