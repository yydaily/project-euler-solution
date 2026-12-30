package main

import (
	"fmt"
	"math"
)

type corner struct{ x, y float64 }

func side(x, y float64) float64 {
	return 2 * (1 - x*y) / (math.Sqrt((x-y)*(x-y)+4) + x + y)
}

func smallest(x, y float64, left, below int) float64 {
	s := side(x, y)
	result := s
	if left > 0 {
		result = math.Min(result, smallest(x+s, y, left-1, below))
	}
	if below > 0 {
		result = math.Min(result, smallest(x, y+s, left, below-1))
	}
	return result
}

func rankOfLast(left, below int) int {
	cutoff := smallest(1, 0, left, below)
	limit := 1 / (cutoff * cutoff)
	count := 0
	stack := []corner{{1, 0}}
	for len(stack) > 0 {
		i := len(stack) - 1
		x, y := stack[i].x, stack[i].y
		stack = stack[:i]
		s := side(x, y)
		if s < cutoff {
			continue
		}
		// Past this point on the bottom row, no upper branch can qualify.
		if y == 0 && x*x*x*cutoff >= 1 {
			a := x * x
			estimate := (limit-a)/2 + math.Log(limit/a)/4
			margin := 1e-10 * (1 + estimate)
			if math.Floor(estimate-1/(4*a)-margin) == math.Floor(estimate+margin) {
				count += int(math.Floor(estimate))
				continue
			}
		}
		count++
		// Visit the upper branch first so the long bottom row stays off the stack.
		stack = append(stack, corner{x + s, y}, corner{x, y + s})
	}
	return count
}

func main() { fmt.Println(rankOfLast(3, 3)) }
