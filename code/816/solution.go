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
	a := make([]int64, n)
	s := int64(290797)
	for i := range a {
		x := s
		s = s * s % 50515093
		a[i] = x<<26 | s
		s = s * s % 50515093
	}
	sort.Slice(a, func(i, j int) bool { return a[i] < a[j] })
	// Try a bounded x sweep before allocating the divide-and-conquer buffer.
	best, budget := int64(1<<60), 8*n
	for i := 1; i < n; i++ {
		x, y := a[i]>>26, a[i]&mask
		for j := i - 1; j >= 0; j-- {
			dx := x - (a[j] >> 26)
			if dx*dx >= best {
				break
			}
			if budget == 0 {
				return math.Sqrt(float64(closest(a, make([]int64, n), 0, n)))
			}
			budget--
			dy := y - (a[j] & mask)
			if d := dx*dx + dy*dy; d < best {
				best = d
			}
		}
	}
	return math.Sqrt(float64(best))
}

func main() {
	fmt.Printf("%.9f\n", solve(2000000))
}
