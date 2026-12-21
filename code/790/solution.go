package main

import (
	"fmt"
	"slices"
)

const side = 50515093

type event struct{ x, lo, hi, delta int }

func solve(t int) int64 {
	events := make([]event, 0, 2*t)
	ys := []int{0, side}
	s := int64(290797)
	for i := 0; i < t; i++ {
		var c [4]int
		for j := range c {
			c[j] = int(s)
			s = s * s % side
		}
		l, r := min(c[2], c[3]), max(c[2], c[3])+1
		ys = append(ys, l, r)
		events = append(events, event{min(c[0], c[1]), l, r, 1}, event{max(c[0], c[1]) + 1, l, r, 11})
	}
	slices.SortFunc(events, func(a, b event) int { return a.x - b.x })
	slices.Sort(ys)
	ys = slices.Compact(ys)
	base := 1
	for base < len(ys)-1 {
		base *= 2
	}
	shift := make([]int, 2*base)
	counts := make([][12]int32, 2*base)
	for i := 0; i < len(ys)-1; i++ {
		counts[base+i][0] = int32(ys[i+1] - ys[i])
	}
	for i := base - 1; i > 0; i-- {
		counts[i][0] = counts[2*i][0] + counts[2*i+1][0]
	}
	var total int64
	prev := 0
	for _, e := range events {
		for k, v := range counts[1] {
			total += int64(e.x-prev) * int64(v) * int64((k+shift[1]+11)%12+1)
		}
		prev = e.x
		lo, _ := slices.BinarySearch(ys, e.lo)
		hi, _ := slices.BinarySearch(ys, e.hi)
		left, right := base+lo, base+hi
		a, b := left/2, (right-1)/2
		for left < right {
			if left%2 == 1 {
				shift[left] = (shift[left] + e.delta) % 12
				left++
			}
			if right%2 == 1 {
				right--
				shift[right] = (shift[right] + e.delta) % 12
			}
			left /= 2
			right /= 2
		}
		// Each histogram excludes the node's own shift.
		for ; a > 0; a, b = a/2, b/2 {
			for _, node := range [2]int{a, b} {
				u, v := 2*node, 2*node+1
				for k := 0; k < 12; k++ {
					counts[node][k] = counts[u][(k+12-shift[u])%12] + counts[v][(k+12-shift[v])%12]
				}
				if a == b {
					break
				}
			}
		}
	}
	return total + int64(side-prev)*12*side
}
func main() { fmt.Println(solve(100000)) }
