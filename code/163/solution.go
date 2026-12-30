package main

import (
	"fmt"
	"math/bits"
)

type line struct{ a, b, c int } // ax + by = c

func main() {
	const n = 36
	var lines []line
	for k := 0; k <= n; k++ {
		lines = append(lines, line{1, 0, k}, line{0, 1, k}, line{1, 1, k})
	}
	for k := 1 - n; k < n; k++ {
		lines = append(lines, line{1, -1, k}, line{2, 1, n + k}, line{1, 2, n + k})
	}
	total := 0
	// Bit j records an intersection with earlier line j.
	var cuts [9 * n][(9*n + 63) / 64]uint64
	for i, l := range lines {
		var seen [6*n + 1]int
		for j, r := range lines[:i] {
			det := l.a*r.b - l.b*r.a
			if det == 0 {
				continue
			}
			// All nonzero determinants divide 6.
			x := 6 * (l.c*r.b - l.b*r.c) / det
			y := 6 * (l.a*r.c - l.c*r.a) / det
			if x < 0 || y < 0 || x+y > 6*n {
				continue
			}
			// On this line x determines y unless the line is vertical.
			t := x
			if l.b == 0 {
				t = y
			}
			for k := 0; k <= j/64; k++ {
				total += bits.OnesCount64(cuts[i][k] & cuts[j][k])
			}
			total -= seen[t]
			seen[t]++
			cuts[i][j/64] |= 1 << (j % 64)
		}
	}
	fmt.Println(total)
}
