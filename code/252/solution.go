package main

import (
	"fmt"
	"sort"
)

type point struct{ x, y int }
type edge struct{ x, y, score int }

func cross(a, b point) int { return a.x*b.y - a.y*b.x }

func less(a, b point) bool { return a.y < b.y || a.y == b.y && a.x < b.x }

func main() {
	state := int64(290797)
	coordinate := func() int {
		state = state * state % 50515093
		return int(state%2000) - 1000
	}
	points := make([]point, 500)
	for i := range points {
		points[i] = point{coordinate(), coordinate()}
	}
	sort.Slice(points, func(i, j int) bool { return less(points[i], points[j]) })

	best := 0
	for start, o := range points {
		rays := make([]point, len(points)-start-1)
		for i, p := range points[start+1:] {
			rays[i] = point{p.x - o.x, p.y - o.y}
		}
		sort.Slice(rays, func(i, j int) bool {
			a, b := rays[i], rays[j]
			if c := cross(a, b); c != 0 {
				return c > 0
			}
			return less(b, a)
		})
		incoming := make([][]edge, len(rays))
		for i, p := range rays {
			nearest := i+1 == len(rays) || cross(p, rays[i+1]) != 0
			bx, by := 0, 0
			for j := i + 1; j < len(rays); j++ {
				area := cross(p, rays[j])
				dx, dy := rays[j].x-p.x, rays[j].y-p.y
				// A previous direction strictly to the left blocks this triangle.
				if area == 0 || bx*dy < by*dx {
					continue
				}
				bx, by = dx, dy
				prefix := 0
				if nearest {
					for _, e := range incoming[i] {
						if e.x*dy > e.y*dx {
							prefix = max(prefix, e.score)
						}
					}
				}
				incoming[j] = append(incoming[j], edge{dx, dy, prefix + area})
				best = max(best, prefix+area)
			}
		}
	}
	fmt.Printf("%.1f\n", float64(best)/2)
}
