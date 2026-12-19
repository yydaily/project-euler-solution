package main

import (
	"fmt"
)

func gcd(a, b int64) int64 {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func smooth(x, limit int64) bool {
	for p := int64(2); p <= limit && x > 1; p++ {
		for x%p == 0 {
			x /= p
		}
	}
	return x == 1
}

func solve(n int64) int64 {
	var exponents []int64
	remaining, square := int64(1), int64(1)
	for p := int64(2); p <= n; p++ {
		d := int64(2)
		for d*d <= p && p%d != 0 {
			d++
		}
		if d*d <= p {
			continue
		}
		var e int64
		for x := n / p; x > 0; x /= p {
			e += x
		}
		exponents = append(exponents, e)
		remaining *= e + 1
		if e%2 != 0 {
			square = 0
		}
	}
	type ratio struct{ x, y int64 }
	states := map[ratio]int64{{1, 1}: 1}
	for i, e := range exponents {
		limit := int64(1)
		if i+1 < len(exponents) {
			limit += exponents[i+1]
		}
		remaining /= e + 1
		next := make(map[ratio]int64)
		for r, ways := range states {
			for k := int64(0); k <= e; k++ {
				x, y := r.x*(k+1), r.y*(e-k+1)
				g := gcd(x, y)
				x, y = x/g, y/g
				if x > remaining || y > remaining || !smooth(x, limit) || !smooth(y, limit) {
					continue
				}
				next[ratio{min(x, y), max(x, y)}] += ways
			}
		}
		states = next
	}
	return (states[ratio{1, 1}] + square) / 2
}
func main() { fmt.Println(solve(100)) }
