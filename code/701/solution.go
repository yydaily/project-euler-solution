package main

import (
	"fmt"
)

func solve(w, h int) float64 {
	states := map[int64]int64{0: 1}
	var labels [7]int
	var size [9]int
	for cell := 0; cell < w*h; cell++ {
		col := cell % w
		next := make(map[int64]int64)
		for key, count := range states {
			best, data := int(key&63), key>>6
			for i := 0; i < w; i++ {
				labels[i] = int(data & 7)
				data >>= 3
			}
			for i := 1; i <= 5; i++ {
				size[i] = int(data & 63)
				data >>= 6
			}
			up, left := labels[col], 0
			if col > 0 {
				left = labels[col-1]
			}
			// On the last row the previous cell has no future neighbor.
			if cell >= w*(h-1) && col > 0 {
				labels[col-1] = 0
			}
			for black := 0; black <= 1; black++ {
				labels[col] = 0
				if black != 0 {
					a := up
					if a == 0 {
						a = left
					}
					if a == 0 {
						a = 8
						size[a] = 0
					}
					if left != 0 && up != 0 && left != up {
						size[a] += size[left]
						for i := 0; i < w; i++ {
							if labels[i] == left {
								labels[i] = a
							}
						}
					}
					labels[col] = a
					size[a]++
					best = max(best, size[a])
				}
				if cell+1 == w*h {
					labels[col] = 0
				}
				// Canonical IDs depend only on the current frontier.
				var rename [9]int
				used := 0
				code := int64(best)
				for i := 0; i < w; i++ {
					a := labels[i]
					if a != 0 && rename[a] == 0 {
						code |= int64(size[a]) << (6 + 3*w + 6*used)
						used++
						rename[a] = used
					}
					code |= int64(rename[a]) << (6 + 3*i)
				}
				next[code] += count
			}
		}
		states = next
	}
	var total int64
	for key, count := range states {
		total += (key & 63) * count
	}
	return float64(total) / float64(int64(1)<<(w*h))
}
func main() { fmt.Printf("%.8f\n", solve(7, 7)) }
