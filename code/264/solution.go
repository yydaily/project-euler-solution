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

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

type point struct{ x, y int }

func before(a, b point) bool { return a.y < b.y || a.y == b.y && a.x < b.x }

func distance(a, b point) float64 { return math.Hypot(float64(a.x-b.x), float64(a.y-b.y)) }

func main() {
	const limit = 100000
	const bound = limit/5 + 10
	total := 0.0
	// B+C = g*(p,q), B-C = t*(-q,p). A is the lowest vertex.
	for g := 1; g <= bound; g++ {
		// q >= 1 implies 2*abs(p) <= p*p + q*q. Parity forces t == g mod 2.
		first := int(math.Sqrt(float64(max(0, 3*g*g-20*g-1)))) + 1
		first += (first + g) % 2
		last := int(math.Sqrt(float64(3*g*g + 20*g + 100)))
		for t := first; t <= last; t += 2 {
			d := 3*g*g - t*t
			radius := min(bound/g, (40*g+100)/abs(d))
			// The sign of d is the sign of 2*g*p - 5.
			low, high := -radius, min(radius, 2/g)
			if d > 0 {
				low, high = 2/g+1, radius
			}
			for p := low; p <= high; p++ {
				num := 40*g*p - 100
				if num%d != 0 {
					continue
				}
				q2 := num/d - p*p
				if q2 <= 0 {
					continue
				}
				q := int(math.Sqrt(float64(q2)))
				if q*q != q2 || gcd(abs(p), q) != 1 {
					continue
				}
				u, v := g*p, g*q
				if (u-t*q)%2 != 0 || (v+t*p)%2 != 0 {
					continue
				}
				a := point{5 - u, -v}
				b := point{(u - t*q) / 2, (v + t*p) / 2}
				c := point{(u + t*q) / 2, (v - t*p) / 2}
				if !before(a, b) || !before(a, c) {
					continue
				}
				length := distance(a, b) + distance(b, c) + distance(c, a)
				if length <= limit {
					total += length
				}
			}
		}
	}
	fmt.Printf("%.4f\n", total)
}
