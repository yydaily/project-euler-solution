package main

import (
	"fmt"
	"math"
)

type path struct {
	u, v int
	ways int64
}

func signedSquare(v int) int64 {
	w := int64(v)
	if v < 0 {
		return -w * w
	}
	return w * w
}

func cost(n int64, a, b int) float64 {
	paths := []path{{0, 0, 1}}
	i, j := 0, 0
	capacity := int64(1)
	for capacity < n {
		left, right := paths[i], paths[j]
		x := signedSquare(left.u+1-right.u) * int64(a)
		y := signedSquare(right.v+1-left.v) * int64(b)
		if x <= y {
			i++
			ways := left.ways
			if x == y {
				j++
				ways += right.ways
			}
			paths = append(paths, path{left.u + 1, left.v, ways})
			capacity += ways
		} else {
			j++
			paths = append(paths, path{right.u, right.v + 1, right.ways})
			capacity += right.ways
		}
	}
	last := paths[len(paths)-1]
	return float64(last.u)*math.Sqrt(float64(a)) + float64(last.v)*math.Sqrt(float64(b))
}

func main() {
	f, g := 1, 1
	answer := 0.
	for k := 1; k <= 30; k++ {
		answer += cost(1_000_000_000_000, k, f)
		f, g = g, f+g
	}
	fmt.Printf("%.8f\n", answer)
}
