package main

import (
	"fmt"
	"math"
)

type point struct{ x, y, z int64 }

func abs(x int64) int64 {
	if x < 0 {
		return -x
	}
	return x
}

func smallest(r int64) float64 {
	square := r * r
	var points []point
	for x := -r; x <= r; x++ {
		for y := -r; y <= r; y++ {
			rest := square - x*x - y*y
			if rest < 0 {
				continue
			}
			z := int64(math.Sqrt(float64(rest)))
			// One point per antipodal pair.
			if z*z == rest && (z > 0 || y > 0 || (y == 0 && x > 0)) {
				points = append(points, point{x, y, z})
			}
		}
	}
	// Fix a representative of the first vertex under signed permutations.
	top, bottom := r, int64(1)
	for _, a := range points {
		if a.x < a.y || a.y < a.z || a.z < 0 {
			continue
		}
		// Choose the first vertex with largest absolute coordinate.
		var choices []point
		for _, p := range points {
			if max(abs(p.x), abs(p.y), abs(p.z)) <= a.x {
				choices = append(choices, p)
			}
		}
		for i, b := range choices {
			u := a.y*b.z - a.z*b.y
			v := a.z*b.x - a.x*b.z
			w := a.x*b.y - a.y*b.x
			ab := a.x*b.x + a.y*b.y + a.z*b.z
			for _, c := range choices[i+1:] {
				det := abs(u*c.x + v*c.y + w*c.z)
				if det == 0 || det*bottom >= 4*square*top {
					continue
				}
				ac := a.x*c.x + a.y*c.y + a.z*c.z
				bc := b.x*c.x + b.y*c.y + b.z*c.z
				// Maximize over both signs of each other vertex.
				den := square + max(ab+abs(ac+bc), -ab+abs(ac-bc))
				if det*bottom < top*den {
					top, bottom = det, den
				}
			}
		}
	}
	return 2 * float64(square) * math.Atan(float64(top)/float64(r*bottom))
}

func main() {
	total := 0.0
	for r := int64(1); r <= 50; r++ {
		total += smallest(r)
	}
	fmt.Printf("%.6f\n", total)
}
