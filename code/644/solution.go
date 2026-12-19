package main

import (
	"fmt"
	"slices"
)

const unit int64 = 10000000000000000
const diag int64 = 14142135623730950

func gain(x int64, a, b float64) float64 {
	return float64(x) * (a/float64(x-unit) + b/float64(x-diag)) / float64(2*unit)
}
func refine(l, r int64, a, b, c, d, best float64) float64 {
	if gain(l, c, d) <= best+1e-11 || r-l <= 1 {
		return best
	}
	m := l + (r-l)/2
	t := float64(m-l) / float64(r-l)
	u, v := a+(c-a)*t, b+(d-b)*t
	best = max(best, gain(m, u, v))
	best = refine(l, m, a, b, u, v, best)
	return refine(m, r, u, v, c, d, best)
}

type jump struct {
	pos      int64
	now, old int
}

func solve(low, high int64) float64 {
	limit := high * unit
	var grid []int64
	for y := int64(0); y <= limit; y += diag {
		for x := y; x <= limit; x += unit {
			grid = append(grid, x)
		}
	}
	slices.Sort(grid)
	changes := make(map[int64]map[int]int)
	slopes := make(map[int64]int64)
	active := make(map[int]int)
	var starts []jump
	old := -1
	for _, x := range grid {
		for v, d := range changes[x] {
			active[v] += d
		}
		delete(changes, x)
		g := 0
		for active[g] != 0 {
			g++
		}
		if g == old {
			continue
		}
		starts = append(starts, jump{x, g, old})
		for _, j := range starts {
			if j.pos > limit-unit-x {
				break
			}
			sum := x + j.pos
			// Add pairs of left endpoints, remove pairs of right endpoints.
			for _, step := range []int64{unit, diag} {
				if changes[sum+step] == nil {
					changes[sum+step] = make(map[int]int)
				}
				row := changes[sum+step]
				row[g^j.now]++
				if j.old >= 0 {
					row[old^j.old]--
				}
			}
			var dot int64
			if g == j.now {
				dot++
			}
			if old == j.now {
				dot--
			}
			if g == j.old {
				dot--
			}
			if j.old >= 0 && old == j.old {
				dot++
			}
			if x != j.pos {
				dot *= 2
			}
			slopes[sum] += dot
		}
		old = g
	}
	var a, b, da, db, last int64
	best := 0.0
	for _, x := range grid {
		c, d := a+da*(x-last), b+db*(x-last)
		if x >= low*unit {
			best = max(best, gain(x, float64(c), float64(d)))
			if last >= low*unit {
				best = refine(last, x, float64(a), float64(b), float64(c), float64(d), best)
			}
		}
		da += slopes[x-unit]
		db += slopes[x-diag]
		last, a, b = x, c, d
	}
	return best
}
func main() { fmt.Printf("%.8f\n", solve(200, 500)) }
