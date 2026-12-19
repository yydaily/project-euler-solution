package main

import (
	"fmt"
	"math"
)

type point struct{ x, y, z int }

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
func stations(r int) []point {
	bad := make([]int, 2*r+1)
	for i := range bad {
		bad[i] = 1
	}
	for p := 3; p <= 2*r; p += 4 {
		if bad[p] != 1 {
			continue
		}
		for k := p; k <= 2*r; k += p {
			t := bad[k/p]
			if t%p == 0 {
				bad[k] = t / p
			} else {
				bad[k] = t * p
			}
		}
	}
	pairs := make([][]point, 2*r+1)
	for a := 0; a*a <= 2*r; a++ {
		for b := 0; b <= a && a*a+b*b <= 2*r; b++ {
			t := a*a + b*b
			pairs[t] = append(pairs[t], point{a, b, 0})
		}
	}
	points := []point{{0, 0, -r}}
	for z := 1 - r; z < r; z++ {
		u, v, g := r-z, r+z, bad[r-z]
		if g != bad[v] {
			continue
		}
		// Multiply Gaussian factors, allowing either conjugate.
		seen := make(map[int]bool)
		for _, a := range pairs[u/g] {
			for _, b := range pairs[v/g] {
				for sign := -1; sign <= 1; sign += 2 {
					x := abs(a.x*b.x-sign*a.y*b.y) * g
					y := abs(a.y*b.x+sign*a.x*b.y) * g
					if !seen[max(x, y)] {
						seen[max(x, y)] = true
						points = append(points, point{max(x, y), min(x, y), z})
					}
				}
			}
		}
	}
	return append(points, point{0, 0, r})
}
func relax(p, q point, cost, best, diameter float64) float64 {
	dz := float64(p.z - q.z)
	if cost+dz*dz >= best {
		return best
	}
	dx, dy := float64(p.x-q.x), float64(p.y-q.y)
	chord2 := dx*dx + dy*dy + dz*dz
	if cost+chord2 >= best {
		return best
	}
	arc := diameter * math.Asin(math.Sqrt(chord2)/diameter)
	return min(best, cost+arc*arc)
}

func risk(r int) float64 {
	a := stations(r)
	next := len(a) - 1
	dist := make([]float64, len(a))
	for i := range dist {
		dist[i] = math.Inf(1)
	}
	dist[next] = 0
	diameter := float64(2 * r)
	// Seed upper bounds with feasible paths in descending height order.
	// The window only affects speed. Dijkstra still checks all remaining pairs.
	for i := next - 1; i >= 0; i-- {
		for j := i + 1; j < len(a) && j <= i+128; j++ {
			dist[i] = relax(a[j], a[i], dist[j], dist[i], diameter)
		}
	}
	for {
		p, cost := a[next], dist[next]
		if p.z == -r {
			halfCircle := math.Pi * float64(r)
			return cost / (halfCircle * halfCircle)
		}
		// Remove the settled vertex and relax every remaining station.
		last := len(a) - 1
		a[next], dist[next] = a[last], dist[last]
		a, dist = a[:last], dist[:last]
		next = 0
		for j, q := range a {
			dist[j] = relax(p, q, cost, dist[j], diameter)
			if dist[j] < dist[next] {
				next = j
			}
		}
	}
}
func main() {
	total := 0.0
	for n := 1; n <= 15; n++ {
		total += risk((1 << n) - 1)
	}
	fmt.Printf("%.10f\n", total)
}
