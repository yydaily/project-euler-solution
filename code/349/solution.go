package main

import (
	"fmt"
	"maps"
)

type point struct{ x, y int }

func solve(steps int64) int64 {
	const period = 104
	dx, dy := [4]int{0, 1, 0, -1}, [4]int{1, 0, -1, 0}
	black := make(map[point]bool)
	x, y, dir := 0, 0, 0
	var skipped int64
	for steps > 0 {
		old := maps.Clone(black)
		sx, sy, facing := x, y, dir
		var path []point
		length := min(steps, period)
		for t := int64(0); t < length; t++ {
			here := point{x, y}
			path = append(path, here)
			if black[here] {
				delete(black, here)
				dir = (dir + 3) % 4
			} else {
				black[here] = true
				dir = (dir + 1) % 4
			}
			x += dx[dir]
			y += dy[dir]
		}
		steps -= length
		a, b := x-sx, y-sy
		if steps < period || facing != dir || (a == 0 && b == 0) {
			continue
		}
		// Compare the entire forward half-plane in the ant's moving frame.
		edge := 0
		for _, z := range path {
			edge = min(edge, (z.x-sx)*a+(z.y-sy)*b)
		}
		before, after := make(map[point]bool), make(map[point]bool)
		for z := range old {
			if (z.x-sx)*a+(z.y-sy)*b >= edge {
				before[z] = true
			}
		}
		for z := range black {
			if (z.x-x)*a+(z.y-y)*b >= edge {
				after[point{z.x - a, z.y - b}] = true
			}
		}
		if maps.Equal(before, after) {
			skipped = steps / period * int64(len(black)-len(old))
			steps %= period
		}
	}
	return skipped + int64(len(black))
}
func main() { fmt.Println(solve(1000000000000000000)) }
