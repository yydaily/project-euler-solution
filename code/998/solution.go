package main

import (
	"fmt"
	"math"
)

type edge struct{ p, h int64 }

func gcd(a, b int64) int64 {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func key(a, b, c int64) [3]int64 {
	if a > b {
		a, b = b, a
	}
	if b > c {
		b, c = c, b
	}
	if a > b {
		a, b = b, a
	}
	return [3]int64{a, b, c}
}

func solve(n int64) int64 {
	rows := make([][]edge, n+1)
	for m := int64(2); m*m <= 2*n; m++ {
		for t := 1 + m%2; t < m; t += 2 {
			if gcd(m, t) != 1 {
				continue
			}
			x, y := m*m-t*t, 2*m*t
			side, off := max(x, y), min(x, y)
			for d := int64(1); d*side <= n; d++ {
				rows[d*side] = append(rows[d*side], edge{d * off, d * (m*m + t*t)})
			}
		}
	}
	var total int64
	for s := int64(1); s <= n; s++ {
		row := rows[s]
		if len(row) == 0 {
			continue
		}
		row = append(row, edge{0, s})
		seen := make(map[[3]int64]bool)
		for i, u := range row {
			p, a := u.p, u.h
			for _, v := range row[:i+1] {
				q, b := v.p, v.h
				blocked := p*q+s*(p+q) >= s*s
				if blocked && p+q <= s {
					seen[key(a, b, p+q)] = true
				}

				// Test both endpoints of the open interval of rotations.
				x, y := (s-p)*(s-p), (s-q)*(s-q)
				if !blocked && ((p > 0 && x < 2*s*q) || (q > 0 && y < 2*s*p)) {
					continue
				}
				r := int64(math.Sqrt(float64(x + y)))
				if r*r == x+y {
					seen[key(a, b, r)] = true
				}
			}
		}
		for sides := range seen {
			total += sides[0] + sides[1] + sides[2]
		}
	}
	return total
}

func main() {
	fmt.Println(solve(1000000))
}
