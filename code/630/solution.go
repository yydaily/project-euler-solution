package main

import (
	"fmt"
	"slices"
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
	keys := make([]int64, 0, n*(n-1)/2)
	for i := range x {
		for j := 0; j < i; j++ {
			dx, dy := x[i]-x[j], y[i]-y[j]
			g := gcd(abs(dx), abs(dy))
			if g == 0 {
				continue
			}
			if dx < 0 || dx == 0 && dy < 0 {
				g = -g
			}
			dx /= g
			dy /= g
			direction := dx*4096 + dy + 2048
			keys = append(keys, (direction<<23)+dx*y[i]-dy*x[i]+(1<<22))
		}
	}
	slices.Sort(keys)
	var lines, parallel, group int64
	previous := int64(-1)
	for _, key := range keys {
		if key == previous {
			continue
		}
		if key>>23 != previous>>23 {
			parallel += group * group
			group = 0
		}
		previous = key
		group++
		lines++
	}
	return lines*lines - parallel - group*group
}
func main() { fmt.Println(solve(2500)) }
