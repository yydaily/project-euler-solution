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
	for pos := 0; pos < k; pos++ {
		i := 0
		for ; i < k; i++ {
			left, right := int64(i)*width, int64(i+1)*width
			if i != pos {
				j := i
				if i > pos {
					j--
				}
				if lo[k-1][j] > left {
					left = lo[k-1][j]
				}
				if hi[k-1][j] < right {
					right = hi[k-1][j]
				}
			}
			if left >= right {
				break
			}
			lo[k][i], hi[k][i] = left, right
		}
		if i == k {
			search(k + 1)
		}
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
