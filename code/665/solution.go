package main

import (
	"fmt"
)

func solve(m int) int64 {
	used, diff, skew := make([]bool, m+2), make([]bool, m+2), make([]bool, 3*m+3)
	origin := 2 * m
	used[0], diff[0], skew[origin] = true, true, true
	gap, positive, negative := 1, 1, 1
	var total int64
	for x := 1; x <= m/2; x++ {
		if used[x] {
			continue
		}
		for diff[gap] {
			gap++
		}
		for skew[origin+positive] {
			positive++
		}
		for skew[origin-negative] {
			negative++
		}
		y := x + gap
		for y <= m-x {
			// Skip the entire occupied interval of y-2x around zero.
			if y > 2*x-negative && y < 2*x+positive {
				y = 2*x + positive
				continue
			}
			if !used[y] && !diff[y-x] && !skew[origin+y-2*x] && !skew[origin+x-2*y] {
				used[y], diff[y-x] = true, true
				skew[origin+y-2*x], skew[origin+x-2*y] = true, true
				total += int64(x + y)
				break
			}
			y++
		}
	}
	return total
}
func main() { fmt.Println(solve(10000000)) }
