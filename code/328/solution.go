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
		// Certify the monotonicity used by the two binary searches.
		for i := 1; i < len(row); i++ {
			if row[i-1].offset-row[i-1].width > row[i].offset-row[i].width {
				panic("non-monotone profile")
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
			// Right cost rises as width grows, while left cost falls.
			row, base := rows[h], h*n
			pivot := func(i int) int { return n - min(row[i].width, last) }
			lo := sort.Search(len(row), func(i int) bool {
				k := pivot(i)
				return k+base+row[i].offset >= left[k]
			})
			if lo > 0 {
				lower = min(lower, left[pivot(lo-1)])
			}
			if lo < len(row) {
				lower = min(lower, pivot(lo)+base+row[lo].offset)
			}

			// For the upper bound, the right cost must cover shorter paths too.
			i := sort.Search(len(row), func(i int) bool {
				return i >= lo && row[i].offset >= -n
			})
			if i > 0 {
				k = pivot(i - 1)
				best = min(best, max(left[k], k+base-n))
			}
			if i < len(row) {
				best = min(best, pivot(i)+base+row[i].offset)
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
