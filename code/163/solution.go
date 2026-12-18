package main

import "fmt"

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
	cuts := make([][]int, len(lines))
	for i, l := range lines {
		cuts[i] = make([]int, i)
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
			cuts[i][j] = 1 + x*(6*n+1) + y
			for k := 0; k < j; k++ {
				if cuts[i][k] != 0 && cuts[j][k] != 0 && cuts[i][k] != cuts[i][j] {
					total++
				}
			}
		}
	}
	fmt.Println(total)
}
