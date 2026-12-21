package main

import (
	"fmt"
)

type point struct{ x, y, z int }

func gcd(u, v int) int {
	for v != 0 {
		u, v = v, u%v
	}
	if u < 0 {
		return -u
	}
	return u
}
func solve(n int) int {
	var fractions, points []point
	for b := 1; b <= n; b++ {
		for a := 1 - b; a < b; a++ {
			if gcd(a, b) == 1 {
				fractions = append(fractions, point{a, b, 0})
			}
		}
	}
	for _, f := range fractions {
		for _, g := range fractions {
			x, y, z := f.x*g.y, f.y*g.x, f.y*g.y
			if x*x+y*y < z*z {
				points = append(points, point{x * z, y * z, x*x + y*y + z*z})
			}
		}
	}
	total := 0
	for _, p := range points {
		if p.x < 0 || p.x > p.y {
			continue
		}
		orbit := 8
		if p.y == 0 {
			orbit = 1
		} else if p.x == 0 || p.x == p.y {
			orbit = 4
		}
		counts := map[[2]int]int{}
		for _, q := range points {
			u, v := q.x*p.z-p.x*q.z, q.y*p.z-p.y*q.z
			if u == 0 && v == 0 {
				continue
			}
			scale := gcd(u, v)
			if u < 0 || (u == 0 && v < 0) {
				scale = -scale
			}
			key := [2]int{u / scale, v / scale}
			total += 2 * orbit * counts[key]
			counts[key]++
		}
	}
	return total
}

func main() {
	fmt.Println(solve(12))
}
