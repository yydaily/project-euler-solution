package main

import (
	"fmt"
)

const m, n = 189, 77
const rhs = m + n
const eps = 1e-10

var tab [m + 1][rhs + 1]float64

func maximise() float64 {
	var basis [m]int
	for i := 0; i < m; i++ {
		basis[i] = n + i
		tab[i][n+i] = 1
	}
	for {
		col := 0
		for col < rhs && tab[m][col] >= -eps {
			col++
		}
		if col == rhs {
			return tab[m][rhs]
		}
		row, best := -1, 1e100
		for i := 0; i < m; i++ {
			if tab[i][col] <= eps {
				continue
			}
			ratio := tab[i][rhs] / tab[i][col]
			if row < 0 || ratio < best-eps || (ratio <= best+eps && basis[i] < basis[row]) {
				row, best = i, ratio
			}
		}
		basis[row] = col
		pivot := tab[row][col]
		for j := 0; j <= rhs; j++ {
			tab[row][j] /= pivot
		}
		for i := 0; i <= m; i++ {
			factor := tab[i][col]
			if i == row || (factor > -eps && factor < eps) {
				continue
			}
			for j := 0; j <= rhs; j++ {
				tab[i][j] -= factor * tab[row][j]
			}
		}
	}
}

func add(row, id, a, b, hidden int) {
	tab[row][id] = 1
	tab[row][b*(b-1)/2+a-1] = float64(b - hidden)
	tab[row][rhs] = float64(b)
}
func solve() float64 {
	for j := 0; j < 21; j++ {
		tab[j][j] = 1
		tab[j][rhs] = 1
	}
	row, id := 21, 21
	for a := 1; a <= 6; a++ {
		for b := a; b <= 6; b++ {
			for c := b; c <= 6; c++ {
				weight := 6
				if a == c {
					weight = 1
				} else if a == b || b == c {
					weight = 3
				}
				tab[m][id] = -float64(weight)
				add(row, id, b, c, a)
				add(row+1, id, a, c, b)
				add(row+2, id, a, b, c)
				row += 3
				id++
			}
		}
	}
	return maximise() / 216
}

func main() {
	fmt.Printf("%.6f\n", solve())
}
