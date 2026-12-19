package main

import (
	"fmt"
	"math"
)

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func generate(bound int, offsets, legs []int32, fill bool) {
	for m := 2; m*m <= bound; m++ {
		for r := 1 + m%2; r < m; r += 2 {
			a, b := m*m-r*r, 2*m*r
			if a+b > bound {
				break
			}
			if gcd(m, r) != 1 {
				continue
			}
			for k := 1; k <= bound/(a+b); k++ {
				x, y := k*a, k*b
				if 2*x <= bound {
					if fill {
						offsets[x]--
						legs[offsets[x]] = int32(y)
					} else {
						offsets[x]++
					}
				}
				if 2*y <= bound {
					if fill {
						offsets[y]--
						legs[offsets[y]] = int32(x)
					} else {
						offsets[y]++
					}
				}
			}
		}
	}
}

func solve(perimeter int) int64 {
	bound := perimeter / 2
	offsets := make([]int32, bound/2+2)
	generate(bound, offsets, nil, false)
	for i := 1; i < len(offsets); i++ {
		offsets[i] += offsets[i-1]
	}
	legs := make([]int32, offsets[len(offsets)-1])
	generate(bound, offsets, legs, true)
	var total int64
	for x := int64(1); x <= int64(bound/2); x++ {
		row := legs[offsets[x]:offsets[x+1]]
		if len(row) < 2 {
			continue
		}
		for _, leg := range row {
			y := int64(leg)
			if 2*y+x >= int64(bound) {
				continue
			}
			side := int64(math.Sqrt(float64(x*x + y*y)))
			room := int64(bound) - x - side
			if room <= y {
				continue
			}
			for _, z := range row {
				h := int64(z) - y
				if h <= y || h > room {
					continue
				}
				square := 4*x*x + h*h
				diag := int64(math.Sqrt(float64(square)))
				if diag*diag == square {
					total += 2 * (x + h + side)
				}
			}
		}
	}
	return total
}
func main() { fmt.Println(solve(10000000)) }
