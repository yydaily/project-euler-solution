package main

import "fmt"

type segment struct{ x, y, a, b int } // Start point and displacement.

func gcd(x, y int) int {
	for y != 0 {
		x, y = y, x%y
	}
	if x < 0 {
		return -x
	}
	return x
}

func interior(t, det int) bool {
	return 0 < t && t < det || det < t && t < 0
}

func main() {
	seed := int64(290797)
	next := func() int {
		seed = seed * seed % 50515093
		return int(seed % 500)
	}
	var lines []segment
	points := make(map[[3]int32]struct{})
	for i := 0; i < 5000; i++ {
		x, y := next(), next()
		a, b := next()-x, next()-y
		for _, line := range lines {
			c, d := line.a, line.b
			det := a*d - b*c
			dx, dy := line.x-x, line.y-y
			t, s := dx*d-dy*c, dx*b-dy*a
			if !interior(t, det) || !interior(s, det) {
				continue
			}

			// Normalize homogeneous coordinates to a positive denominator.
			px, py := x*det+a*t, y*det+b*t
			g := gcd(gcd(px, py), det)
			if det < 0 {
				g = -g
			}
			key := [3]int32{int32(px / g), int32(py / g), int32(det / g)}
			points[key] = struct{}{}
		}
		lines = append(lines, segment{x, y, a, b})
	}
	fmt.Println(len(points))
}
