package main

import (
	"fmt"
	"math"
)

type point struct{ x, y, z int64 }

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
			if z*z == rest {
				points = append(points, point{x, y, z})
				if z != 0 {
					points = append(points, point{x, y, -z})
				}
			}
		}
	}
	// Fix a representative of the first vertex under signed permutations.
	top, bottom := r, int64(1)
	for _, a := range points {
		if a.x < a.y || a.y < a.z || a.z < 0 {
			continue
		}
		for i, b := range points {
			u := a.y*b.z - a.z*b.y
			v := a.z*b.x - a.x*b.z
			w := a.x*b.y - a.y*b.x
			base := square + a.x*b.x + a.y*b.y + a.z*b.z
			for _, c := range points[i+1:] {
				det := u*c.x + v*c.y + w*c.z
				if det == 0 {
					continue
				}
				if det < 0 {
					det = -det
				}
				den := base + (a.x+b.x)*c.x + (a.y+b.y)*c.y + (a.z+b.z)*c.z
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
