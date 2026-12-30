package main

import (
	"fmt"
)

func flatter(dx, dy, width, rise int64) bool {
	if dx <= 100000000000 && width <= 100000000000 {
		return dx*rise > width*dy
	}
	if dx/dy != width/rise {
		return dx/dy > width/rise
	}
	return (dx%dy)*rise > (width%rise)*dy
}

func solve(n int) int {
	const limit = 90000000
	composite := make([]bool, limit/2)
	for p := 3; p*p < limit; p += 2 {
		if !composite[p/2] {
			for j := p * p / 2; j < limit/2; j += p {
				composite[j] = true
			}
		}
	}
	x, y := make([]int64, n), make([]int32, n)
	down, peaks := 0, 1
	for p := 3; p < limit && peaks < n; p += 2 {
		if composite[p/2] {
			continue
		}
		if down == 0 {
			down = p
		} else {
			x[peaks] = x[peaks-1] + int64(down+p)
			y[peaks] = y[peaks-1] + int32(p-down)
			peaks++
			down = 0
		}
	}
	if peaks != n {
		panic("sieve limit")
	}
	start := make([]int, n+1)
	visible := make([]int32, 0, 8*n)
	for i := 1; i < n; i++ {
		j := i - 1
		// The first entry of every nonempty list is implicit.
		for j > 0 {
			width, rise := x[i]-x[j], int64(y[i]-y[j])
			if flatter(x[j]-x[j-1], int64(y[j]-y[j-1]), width, rise) {
				j--
			} else {
				lo, hi := start[j], start[j+1]
				for lo < hi {
					mid := (lo + hi) / 2
					k := visible[mid]
					if flatter(x[j]-x[k], int64(y[j]-y[k]), width, rise) {
						hi = mid
					} else {
						lo = mid + 1
					}
				}
				if lo == start[j+1] {
					break
				}
				j = int(visible[lo])
			}
			visible = append(visible, int32(j))
		}
		start[i+1] = len(visible)
	}
	return len(visible) + n - 1
}
func main() { fmt.Println(solve(2500000)) }
