package main

import (
	"fmt"
	"sort"
)

type segment struct{ x, y, a, b int } // Start point and displacement.

func gcd(x, y int) int {
	for y != 0 {
		x, y = y, x%y
	}
	if x < 0 {
		return -x
	}
	return x
}

func interior(t, det int) bool {
	return 0 < t && t < det || det < t && t < 0
}

func segments() []segment {
	seed := int64(290797)
	next := func() int {
		seed = seed * seed % 50515093
		return int(seed % 500)
	}
	// Ordering points by 500*x+y gives their order along each line.
	groups := make(map[[3]int][][2]int)
	for i := 0; i < 5000; i++ {
		x, y := next(), next()
		a, b := next()-x, next()-y
		lo, hi := 500*x+y, 500*(x+a)+y+b
		if lo == hi {
			continue
		}
		g := gcd(a, b)
		if lo > hi {
			lo, hi = hi, lo
			g = -g
		}
		u, v := a/g, b/g
		key := [3]int{u, v, u*y - v*x}
		groups[key] = append(groups[key], [2]int{lo, hi})
	}

	var lines []segment
	add := func(lo, hi int) {
		lines = append(lines, segment{lo / 500, lo % 500, hi/500 - lo/500, hi%500 - lo%500})
	}
	for _, intervals := range groups {
		sort.Slice(intervals, func(i, j int) bool { return intervals[i][0] < intervals[j][0] })
		lo, hi := intervals[0][0], intervals[0][1]
		for _, interval := range intervals[1:] {
			if interval[0] < hi { // Touching endpoints must stay excluded.
				if interval[1] > hi {
					hi = interval[1]
				}
			} else {
				add(lo, hi)
				lo, hi = interval[0], interval[1]
			}
		}
		add(lo, hi)
	}
	return lines
}

func main() {
	lines := segments()
	total := 0
	single := make(map[int64]bool)
	for i, current := range lines {
		clear(single)
		x, y, a, b := current.x, current.y, current.a, current.b
		for _, line := range lines[:i] {
			c, d := line.a, line.b
			det := a*d - b*c
			dx, dy := line.x-x, line.y-y
			t, s := dx*d-dy*c, dx*b-dy*a
			if !interior(t, det) || !interior(s, det) {
				continue
			}

			// Denominators below 2^19 separate unequal parameters by more than 2^-38.
			key := int64(t) * (1 << 38) / int64(det)
			_, found := single[key]
			single[key] = !found
		}
		// A repeated parameter means two earlier segments already intersected there.
		for _, once := range single {
			if once {
				total++
			}
		}
	}
	fmt.Println(total)
}
