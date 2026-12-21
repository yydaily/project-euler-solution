package main

import (
	"fmt"
	"math"
	"sort"
)

const mask int64 = (1 << 26) - 1

func closest(a, buf []int64, l, r int) int64 {
	if r-l < 2 {
		return 1 << 60
	}
	m := (l + r) / 2
	center := a[m] >> 26
	best := closest(a, buf, l, m)
	if v := closest(a, buf, m, r); v < best {
		best = v
	}
	// Merge by y, then reuse the buffer for the central strip.
	i, j := l, m
	for k := l; k < r; k++ {
		if j == r || i < m && a[i]&mask <= a[j]&mask {
			buf[k] = a[i]
			i++
		} else {
			buf[k] = a[j]
			j++
		}
	}
	copy(a[l:r], buf[l:r])
	size := 0
	for _, v := range a[l:r] {
		x, y := v>>26, v&mask
		if (x-center)*(x-center) >= best {
			continue
		}
		for t := size - 1; t >= 0; t-- {
			dy := y - (buf[t] & mask)
			if dy*dy >= best {
				break
			}
			dx := x - (buf[t] >> 26)
			if d := dx*dx + dy*dy; d < best {
				best = d
			}
		}
		buf[size] = v
		size++
	}
	return best
}

func solve(n int) float64 {
	a, buf := make([]int64, n), make([]int64, n)
	s := int64(290797)
	for i := range a {
		x := s
		s = s * s % 50515093
		a[i] = x<<26 | s
		s = s * s % 50515093
	}
	sort.Slice(a, func(i, j int) bool { return a[i] < a[j] })
	return math.Sqrt(float64(closest(a, buf, 0, n)))
}

func main() {
	fmt.Printf("%.9f\n", solve(2000000))
}
