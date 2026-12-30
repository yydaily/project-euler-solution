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
func solve(perimeter int64) int64 {
	s := perimeter / 2
	limit := int64(float64(s) / math.Sqrt(27))
	legs := make([][]int64, limit+1)
	// The minimum semiperimeter for this triple occurs when the other tangents are equal.
	for m := 2; int64(m*m) < s; m++ {
		for n := 1 + m%2; n < m; n += 2 {
			h := int64(m*m + n*n)
			if h >= s {
				break
			}
			r, x := int64(m*m-n*n), int64(2*m*n)
			if r > x {
				r, x = x, r
			}
			if r > limit {
				continue
			}
			copies := s * x / (x*x + 2*r*(r+h))
			if copies == 0 || gcd(m, n) != 1 {
				continue
			}
			for k := int64(1); k <= copies && k*r <= limit; k++ {
				legs[k*r] = append(legs[k*r], k*x)
			}
		}
	}
	var total int64
	for r, list := range legs {
		rr := int64(r) * int64(r)
		for i, x := range list {
			for _, y := range list[:i+1] {
				if x+y >= s {
					continue
				}
				num, den := rr*(x+y), x*y-rr
				if num%den != 0 {
					continue
				}
				z := num / den
				if z > x || z > y || x+y+z > s {
					continue
				}
				total += 2 * (x + y + z)
				for _, t := range []int64{x, y, z} {
					total += int64(math.Sqrt(float64(t*t + rr)))
				}
			}
		}
	}
	return total
}
func main() { fmt.Println(solve(10000000)) }
