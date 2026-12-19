package main

import (
	"fmt"
	"math"
)

func gcd(a, b int64) int64 {
	for b != 0 {
		a, b = b, a%b
	}
	if a < 0 {
		return -a
	}
	return a
}

func solve(limit int64) int64 {
	var total int64
	// Sort the primitive x-coordinates, with w determined by the centroid.
	for u := int64(-7); u <= 7; u++ {
		for v := u; v <= 7; v++ {
			w := -u - v
			if v > w || gcd(u, v) != 1 {
				continue
			}
			q := u*u + u*v + v*v
			if 39%q != 0 {
				continue
			}
			d, width, height := 39/q, w, w-u
			if -u > width {
				width = -u
			}
			copies := int64(2)
			if u == v || v == w {
				copies = 1
			}
			// Each orbit of k^2 - 3*m^2 = d has one seed with k > 2*m.
			for seed := int64(0); seed*seed <= d; seed++ {
				m := seed
				k := int64(math.Sqrt(float64(d + 3*m*m)))
				if k <= 2*m || k*k-3*m*m != d {
					continue
				}
				for k*width <= limit && m*height <= limit {
					total += copies * 3 * q * k * m
					k, m = 2*k+3*m, k+2*m
				}
			}
		}
	}
	return total
}

func main() { fmt.Println(solve(1_000_000_000)) }
