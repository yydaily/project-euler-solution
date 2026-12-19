package main

import (
	"fmt"
)

func solve(rank int) int {
	// Fractional logarithms relative to log10(1.23), scaled by 10^18.
	const width int64 = 3516573722837138
	const up, down int64 = 1879150140314262, 2331253109434583
	j, x := 90, int64(2794498318909637)
	for i := 1; i < rank; i++ {
		if x+up < width {
			j += 196
			x += up
		} else if x >= down {
			j += 289
			x -= down
		} else {
			j += 485
			x += up - down
		}
	}
	return j
}
func main() { fmt.Println(solve(678910)) }
