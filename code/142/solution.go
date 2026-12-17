package main

import (
	"fmt"
	"math"
)

func isSquare(n int) bool {
	root := int(math.Sqrt(float64(n)))
	return root*root == n
}

func main() {
	// Both x+z and x-z are squares with square complements in A = x+y.
	best := 0
	for h := 1; best == 0 || h*h < best; h++ {
		a := h * h
		var legs []int
		for i := 1; i < h; i++ {
			c := i * i
			if !isSquare(a - c) {
				continue
			}
			for _, d := range legs {
				b := c + d - a // x-y
				if b > 0 && (c-d)%2 == 0 && isSquare(b) {
					total := a + (c-d)/2
					if best == 0 || total < best {
						best = total
					}
				}
			}
			legs = append(legs, c)
		}
	}
	fmt.Println(best)
}
