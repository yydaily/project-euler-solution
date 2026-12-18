package main

import (
	"fmt"
	"sort"
)

type entry struct{ width, offset int }

func profiles(limit int) [][]entry {
	rows := [][]entry{{{1, 0}}, {{3, -1}}}
	for h := 2; 1<<h <= limit; h++ {
		half := 1 << (h - 1)
		var row []entry
		// Longest path on the left, then on the right. Drop dominated entries.
		for side := 0; side < 2; side++ {
			for _, e := range rows[h-1] {
				width, offset := e.width+half, e.offset-h*half+1
				if side == 1 {
					width, offset = e.width+2*half, e.offset-e.width
				}
				for len(row) > 0 && row[len(row)-1].offset >= offset {
					row = row[:len(row)-1]
				}
				row = append(row, entry{width, offset})
			}
		}
		rows = append(rows, row)
	}
	return rows
}

func solve(limit int) int64 {
	rows := profiles(limit)
	left := make([]int, limit+2)
	left[1], left[2] = 1, 2
	previous := 0
	var total int64
	for n := 2; n <= limit; n++ {
		// Rotating the right child up rules out pivots below first.
		first := sort.Search(n+1, func(k int) bool { return k >= 1 && left[k] > previous-n })
		last := n - first
		best, lower := previous+n-1, previous+n-1
		for h := len(rows) - 1; h >= 0; h-- {
			size := 1 << h
			if size > last {
				continue
			}
			s := min(last, 2*size-1)
			k := n - s
			if left[k] >= best {
				break
			}
			// Bound any right subtree taller than h.
			extra := max((h+1)*(h+2)/2, s-size)
			lower = min(lower, max(left[k], (h+2)*k+extra))
			for _, e := range rows[h] {
				if n-s+h*n+e.offset >= best {
					break
				}
				k = n - min(e.width, last)
				if left[k] < best {
					bound := max(left[k], k+h*n+e.offset)
					lower = min(lower, bound)
					best = min(best, max(bound, k+(h-1)*n))
				}
				if e.width >= last {
					break
				}
			}
		}
		if lower != best {
			panic("unresolved search cost")
		}
		left[n+1] = n + 1 + best
		previous = best
		total += int64(best)
	}
	return total
}

func main() { fmt.Println(solve(200000)) }
