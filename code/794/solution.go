package main

import (
	"fmt"
)

const N = 17

var lo, hi [N + 1][N]int64
var unit, best int64

func search(k int) {
	if k > N {
		var sum int64
		for _, x := range lo[N] {
			sum += x
		}
		if sum < best {
			best = sum
		}
		return
	}
	width := unit / int64(k)
	first, last := 0, k-1
	for j := 0; j < k-1; j++ {
		cut := int64(j+1) * width
		if hi[k-1][j] <= cut {
			first = j + 1
		} else if lo[k-1][j] >= cut && j < last {
			last = j
		}
		if first > last {
			return
		}
	}
	for j := 0; j < first; j++ {
		lo[k][j] = lo[k-1][j]
		hi[k][j] = hi[k-1][j]
		if cut := int64(j+1) * width; hi[k][j] > cut {
			hi[k][j] = cut
		}
	}
	lo[k][first], hi[k][first] = int64(first)*width, int64(first+1)*width
	for j := first; j < k-1; j++ {
		lo[k][j+1] = lo[k-1][j]
		if cut := int64(j+1) * width; lo[k][j+1] < cut {
			lo[k][j+1] = cut
		}
		hi[k][j+1] = hi[k-1][j]
	}
	search(k + 1)
	// Moving the insertion one slot only changes two intervals.
	for pos := first; pos < last; pos++ {
		cut := int64(pos+1) * width
		lo[k][pos], hi[k][pos] = lo[k-1][pos], cut
		lo[k][pos+1], hi[k][pos+1] = cut, cut+width
		search(k + 1)
	}
}

func solve() float64 {
	unit = 1
	for k := 1; k <= N; k++ {
		unit *= int64(k)
	}
	best = N * unit
	search(1)
	return float64(best) / float64(unit)
}

func main() {
	fmt.Printf("%.12f\n", solve())
}
