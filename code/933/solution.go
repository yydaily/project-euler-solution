package main

import (
	"fmt"
)

func solve(width, height int) int64 {
	grundy := make([][]int, width+1)
	grundy[1] = []int{0, 0}
	var total int64
	stable := 1
	for w := 2; w <= width; w++ {
		bound := 2 * stable
		if bound > height {
			bound = height
		}
		pairs := make([][]int, w/2+1)
		start := make([]int, w/2+1)
		for i := 1; i <= w/2; i++ {
			row := make([]int, bound+1)
			for _, a := range [][]int{grundy[i], grundy[w-i]} {
				for j := 1; j <= bound; j++ {
					k := j
					if k >= len(a) {
						k = len(a) - 1
					}
					row[j] ^= a[k]
				}
			}
			pairs[i] = row
			t := bound
			for t > 1 && row[t] == row[t-1] {
				t--
			}
			start[i] = t
		}
		g, seen := make([]int, bound+1), make([]int, w*bound+1)
		wins, fixedWins := 0, 0
		for h := 2; h <= bound; h++ {
			wins = 0
			for i := 1; i <= w/2; i++ {
				row, mult, t := pairs[i], 2, start[i]
				if 2*i == w {
					mult = 1
				}
				if h >= 2*t {
					seen[0] = bound
					fixedWins += mult
					continue
				}
				first := 1
				if h > t {
					x := row[h-t] ^ row[t]
					if x < len(seen) {
						seen[x] = bound
					}
					if x == 0 {
						fixedWins += 2 * mult
					}
					first = h - t + 1
				}
				for j := first; j <= h/2; j++ {
					x := row[j] ^ row[h-j]
					if x < len(seen) && seen[x] < h {
						seen[x] = h
					}
					if x == 0 {
						wins += mult
						if 2*j != h {
							wins += mult
						}
					}
				}
			}
			wins += fixedWins
			for seen[g[h]] >= h {
				g[h]++
			}
			total += int64(wins)
		}
		rest := int64(height - bound)
		total += rest*int64(wins) + int64(w-1)*rest*(rest+1)/2
		for bound > 1 && g[bound] == g[bound-1] {
			bound--
		}
		if stable < bound {
			stable = bound
		}
		grundy[w] = g[:bound+1]
	}
	return total
}

func main() {
	fmt.Println(solve(123, 1234567))
}
