package main

import (
	"fmt"
	"math"
	"math/cmplx"
)

type node struct {
	x    float64
	edge complex128
}

func support(direction complex128) float64 {
	level := []node{{0, direction}}
	best := 0.
	for len(level) > 0 {
		var children []node
		for _, item := range level {
			x, edge := item.x, item.edge
			if x+10*cmplx.Abs(edge) <= best+1e-14 {
				continue
			}
			top := x - imag(edge)
			best = math.Max(best, math.Max(x, top)+math.Max(0, real(edge)))
			left := edge * (0.64 + 0.48i)
			children = append(children, node{top, left}, node{top + real(left), edge - left})
		}
		level = children
	}
	return best
}

func main() {
	width := support(1) + support(-1)
	height := support(1i) + support(-1i)
	fmt.Printf("%.10f\n", width*height)
}
