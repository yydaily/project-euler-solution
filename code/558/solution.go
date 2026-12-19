package main

import (
	"fmt"
	"math"
)

var r = [...]int64{14655, 7123, 1876, 7680, 2665, 6731, 2252, 1993, 9108, 255, 7756, 8472}
var r2 = [...]int64{21478, 9903, 5704, 7873, 5402, 6214, 9649, 3098, 7364, 9167, 6615, 370}

func abs(x int64) int64 {
	if x < 0 {
		return -x
	}
	return x
}
func nonnegative(a, b, c int64) bool {
	if b == 0 && c == 0 {
		return a >= 0
	}
	v := float64(a) + 1.465571231876768*float64(b) + 2.1478990357047874*float64(c)
	bound := abs(b) + abs(c)
	if math.Abs(v) > 1e-14*float64(abs(a)+bound) {
		return v > 0
	}
	// Resolve close cases using base-10000 chunks.
	t := a
	for i := range r {
		t = 10000*t + r[i]*b + r2[i]*c
		if abs(t) > bound {
			return t > 0
		}
	}
	panic("insufficient precision")
}
func solve(n int64) int64 {
	var powers [][3]int64
	x, y, z := int64(1), int64(0), int64(0)
	for nonnegative(n*n-x, -y, -z) {
		powers = append(powers, [3]int64{x, y, z})
		x, y, z = z, x, y+z
	}
	var total int64
	for j := int64(1); j <= n; j++ {
		a, b, c := j*j, int64(0), int64(0)
		i := len(powers) - 1
		for i >= 0 {
			p := powers[i]
			if nonnegative(a-p[0], b-p[1], c-p[2]) {
				a, b, c = a-p[0], b-p[1], c-p[2]
				total++
				i -= 3
			} else {
				i--
			}
		}
		for a != 0 || b != 0 || c != 0 {
			a, b, c = c, a, b+c
			i++
			if i >= 0 && nonnegative(a-1, b, c) {
				a--
				total++
				i = -3
			}
		}
	}
	return total
}
func main() { fmt.Println(solve(5000000)) }
