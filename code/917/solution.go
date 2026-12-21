package main

import (
	"fmt"
)

type point struct{ x, y int64 }
type hull []point

func (h hull) dx(i int) int64 { return h[i+1].x - h[i].x }
func (h hull) dy(i int) int64 { return h[i+1].y - h[i].y }

func (h hull) add(i, v int64) hull {
	for len(h) >= 2 {
		k := len(h) - 2
		if h.dy(k)*(i-h[k+1].x) < (v-h[k+1].y)*h.dx(k) {
			break
		}
		h = h[:k+1]
	}
	return append(h, point{i, v})
}

func solve(n int64) int64 {
	var a, b hull
	var s, total int64 = 102022661, 0
	for k := int64(0); k < n; k++ {
		t := s * s % 998388889
		a = a.add(k, s)
		b = b.add(k, t)
		total += s + t
		s = t * t % 998388889
	}

	i, j := 0, 0
	for i+1 < len(a) || j+1 < len(b) {
		if j+1 == len(b) || (i+1 < len(a) && a.dy(i)*b.dx(j) <= b.dy(j)*a.dx(i)) {
			total += a.dx(i) * b[j].y
			i++
		} else {
			total += b.dx(j) * a[i].y
			j++
		}
	}
	return total
}

func main() {
	fmt.Println(solve(10000000))
}
