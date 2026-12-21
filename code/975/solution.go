package main

import (
	"fmt"
	"math"
)

func extrema(a, b int) []float64 {
	s, d := a+b, b-a
	den := s * d
	values := []float64{0}
	i, j := 2*d, s
	for i < den || j < den {
		if i == j {
			i += 2 * d
			j += 2 * s
			continue
		}
		t := i
		if i < j {
			i += 2 * d
		} else {
			t = j
			j += 2 * s
		}
		x := math.Cos(math.Pi * float64(t*a%(2*den)) / float64(den))
		y := math.Cos(math.Pi * float64(t*b%(2*den)) / float64(den))
		values = append(values, 0.5-(float64(b)*x+float64(a)*y)/float64(2*s))
	}
	return append(values, 1)
}
func path(a, b, c, d int) float64 {
	x, y := extrema(a, b), extrema(c, d)
	i, j, dx, dy := 1, 1, 1, 1
	up := true
	z, total, err := 0.0, 0.0, 0.0
	for {
		u, v := x[i], y[j]
		if u == v {
			return total + (1 - z)
		}
		h := u
		if (u < v) == up {
			dy = -dy
		} else {
			h = v
			dx = -dx
		}
		i += dx
		j += dy
		change := math.Abs(h-z) - err
		temp := total + change
		err = (temp - total) - change
		total = temp
		up = !up
		z = h
	}
}
func prime(p int) bool {
	for i := 2; i*i <= p; i++ {
		if p%i == 0 {
			return false
		}
	}
	return true
}
func solve(low, high int) float64 {
	sum := 0.0
	for q := low; q <= high; q++ {
		if prime(q) {
			for p := low; p < q; p++ {
				if prime(p) {
					sum += path(p, q, p, 2*q-p)
				}
			}
		}
	}
	return sum
}

func main() {
	fmt.Printf("%.5f\n", solve(500, 1000))
}
