package main

import (
	"fmt"
	"math"
)

func gcd(a, b int) int {
	if b < 0 {
		b = -b
	}
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func main() {
	const radius = 105
	const limit = radius*radius - 1
	// The vertical line contributes radius - 1 points on each ray.
	var singles, pairs, triples int64 = radius - 1, 0, 0
	for x := 1; x < radius; x++ {
		for y := 1 - radius; y < radius; y++ {
			norm := x*x + y*y
			if norm > limit || gcd(x, y) != 1 {
				continue
			}
			weight := int64(math.Sqrt(float64(limit / norm)))
			triples += weight * pairs
			pairs += weight * singles
			singles += weight
		}
	}
	// Exactly two choices of ray signs surround the origin.
	fmt.Println(2 * triples)
}
