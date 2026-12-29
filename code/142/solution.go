package main

import (
	"fmt"
	"math"
	"sort"
)

func isSquare(n int) bool {
	root := int(math.Sqrt(float64(n)))
	return root*root == n
}

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func legSquares(low int) [][]int {
	// Group both squared legs by hypotenuse in [low, 2*low).
	groups := make([][]int, low)
	high := 2 * low
	for m := 2; m*m < high; m++ {
		for n := 1 + m%2; n < m; n += 2 {
			base := m*m + n*n
			if base >= high {
				break
			}
			if gcd(m, n) != 1 {
				continue
			}
			first := (low + base - 1) / base * base
			for h := first; h < high; h += base {
				k := h / base
				u, v := k*(m*m-n*n), 2*k*m*n
				groups[h-low] = append(groups[h-low], u*u, v*v)
			}
		}
	}
	return groups
}

func main() {
	best := 0
	for low := 1; best == 0 || low*low < best; low *= 2 {
		for offset, legs := range legSquares(low) {
			h := low + offset
			a := h * h
			if best != 0 && a >= best {
				break
			}
			sort.Ints(legs)
			for i, c := range legs {
				for _, d := range legs[:i] {
					b := c + d - a // x-y
					if b > 0 && (c-d)%2 == 0 && isSquare(b) {
						total := a + (c-d)/2
						if best == 0 || total < best {
							best = total
						}
					}
				}
			}
		}
	}
	fmt.Println(best)
}
