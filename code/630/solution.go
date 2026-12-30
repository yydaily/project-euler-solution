package main

import (
	"fmt"
)

func gcd(a, b int64) int64 {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func abs(x int64) int64 {
	if x < 0 {
		return -x
	}
	return x
}
func solve(n int) int64 {
	x, y := make([]int64, n), make([]int64, n)
	state := int64(290797)
	next := func() int64 { state = state * state % 50515093; return state%2000 - 1000 }
	for i := range x {
		x[i], y[i] = next(), next()
	}
	// Each direction stores four times the line count plus 0, 1 or 2 hits.
	groups := make([]int16, 1<<23)
	touched := make([]int64, 0, n)
	duplicate := make([]bool, n)
	var lines, total int64
	for i := range x {
		touched = touched[:0]
		for j := 0; j < i; j++ {
			if duplicate[j] {
				continue
			}
			dx, dy := x[i]-x[j], y[i]-y[j]
			g := gcd(abs(dx), abs(dy))
			if g == 0 {
				duplicate[i] = true
				break
			}
			if dx < 0 || dx == 0 && dy < 0 {
				g = -g
			}
			direction := dx/g*4096 + dy/g + 2048
			hits := groups[direction] % 4
			if hits == 0 {
				touched = append(touched, direction)
			}
			if hits < 2 {
				groups[direction]++
			}
		}
		for _, direction := range touched {
			count, hits := groups[direction]/4, groups[direction]%4
			// Exactly one earlier point means a new line.
			if !duplicate[i] && hits == 1 {
				total += 2 * (lines - int64(count))
				lines++
				count++
			}
			groups[direction] = 4 * count
		}
	}
	return total
}

func main() { fmt.Println(solve(2500)) }
