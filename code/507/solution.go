package main

import (
	"fmt"
	"math"
)

type vector [3]int64

func abs(v int64) int64 {
	if v < 0 {
		return -v
	}
	return v
}
func norm(a vector) int64 { return abs(a[0]) + abs(a[1]) + abs(a[2]) }
func subtract(b, a vector, q int64) vector {
	return vector{b[0] - q*a[0], b[1] - q*a[1], b[2] - q*a[2]}
}
func shortest(a, b vector) int64 {
	for {
		if norm(a) > norm(b) {
			a, b = b, a
		}
		if norm(a) == 0 {
			return 0
		}
		// The quotient accelerates the search. Both neighbours certify the minimum.
		i := 0
		for j := 1; j < 3; j++ {
			if abs(a[j]) > abs(a[i]) {
				i = j
			}
		}
		q := int64(math.Round(float64(b[i]) / float64(a[i])))
		c := subtract(b, a, q)
		if norm(c) >= norm(b) {
			c = subtract(b, a, 1)
		}
		if norm(c) >= norm(b) {
			c = subtract(b, a, -1)
		}
		if norm(c) >= norm(b) {
			return norm(a)
		}
		b = c
	}
}
func solve(n int) int64 {
	var x, y, z, total int64 = 0, 0, 1, 0
	var r [12]int64
	for t := 0; t < n; t++ {
		for i := range r {
			r[i] = y
			x, y, z = y, z, (x+y+z)%10000000
		}
		a := vector{r[0] - r[1], r[2] + r[3], r[4] * r[5]}
		b := vector{r[6] - r[7], r[8] + r[9], r[10] * r[11]}
		total += shortest(a, b)
	}
	return total
}
func main() { fmt.Println(solve(20000000)) }
