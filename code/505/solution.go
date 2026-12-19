package main

import (
	"fmt"
)

const mask int64 = (1 << 60) - 1

func search(n, k, x, parent, low, high int64, leftFirst bool) int64 {
	if k >= n {
		return x
	}
	pair := [2]int64{(3*x + 2*parent) & mask, (2*x + 3*parent) & mask}
	// Reflection reverses the endpoints of the search window.
	for i := int64(0); i < 2; i++ {
		child := i
		if !leftFirst {
			child = 1 - i
		}
		y := search(n, 2*k+child, pair[child], x, mask-high, mask-low, !leftFirst)
		high = min(high, mask-y)
		if high <= low {
			break
		}
	}
	return high
}
func main() { fmt.Println(search(1000000000000, 1, 1, 0, 0, mask, false)) }
