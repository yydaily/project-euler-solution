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
		for first := 0; first < len(rays); {
			end := first + 1
			for end < len(rays) && cross(rays[first], rays[end]) == 0 {
				end++
			}
			// Process sources nearest first so incoming edges are in angular order.
			for i := end - 1; i >= first; i-- {
				p := rays[i]
				previous := incoming[i]
				if i != end-1 {
					previous = nil
				}
				bx, by, prefix := 0, 0, 0
				for j := end; j < len(rays); j++ {
					dx, dy := rays[j].x-p.x, rays[j].y-p.y
					if bx*dy < by*dx {
						continue
					}
					bx, by = dx, dy
					// Valid outgoing directions only turn left.
					for len(previous) > 0 && previous[0].x*dy > previous[0].y*dx {
						prefix = max(prefix, previous[0].score)
						previous = previous[1:]
					}
					score := prefix + cross(p, rays[j])
					incoming[j] = append(incoming[j], edge{dx, dy, score})
					best = max(best, score)
				}
			}
			first = end
		}
	}
	fmt.Printf("%.1f\n", float64(best)/2)
}
