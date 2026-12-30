package main

import (
	"fmt"
	"math"
)

var length, count [51]int
var fact [101]float64

func area(size int) float64 {
	// t is the actual half-angle of the longest edge, including a major arc.
	longest, t := float64(length[0]), 0.0
	angle := float64(count[0]) * math.Pi / 2
	for i := 1; i < size; i++ {
		angle += float64(count[i]) * math.Asin(float64(length[i])/longest)
	}
	if angle < math.Pi {
		lo, hi := math.Pi/2, math.Pi
		for it := 0; it < 50; it++ {
			t = (lo + hi) / 2
			x := math.Sin(t) / longest
			angle = t
			for i := 1; i < size; i++ {
				angle += float64(count[i]) * math.Asin(float64(length[i])*x)
			}
			if angle < math.Pi {
				lo = t
			} else {
				hi = t
			}
		}
		t = (lo + hi) / 2
	} else {
		// The angle sum is increasing and concave here. Newton from below.
		for it := 0; it < 50; it++ {
			x, slope := math.Sin(t)/longest, 0.0
			angle = float64(count[0]) * t
			for i := 1; i < size; i++ {
				y := float64(length[i]) * x
				angle += float64(count[i]) * math.Asin(y)
				slope += float64(count[i]*length[i]) / math.Sqrt(1-y*y)
			}
			if math.Pi-angle <= 1e-14 {
				break
			}
			t = min(math.Pi/2, t+(math.Pi-angle)/(float64(count[0])+math.Cos(t)*slope/longest))
		}
	}
	x := math.Sin(t) / longest
	value := float64(count[0]) * longest * math.Cos(t)
	for i := 1; i < size; i++ {
		y := float64(length[i]) * x
		value += float64(count[i]*length[i]) * math.Sqrt(1-y*y)
	}
	return value / (4 * x)
}
func partitions(extra, cap, left, size int) float64 {
	if extra == 0 {
		length[size] = 1
		count[size] = left
		return area(size+1) / fact[left]
	}
	total := 0.0
	for d := min(cap, extra); d >= 1; d-- {
		length[size] = d + 1
		start := 1
		if d == 1 {
			start = extra
		}
		for t := start; t*d <= extra; t++ {
			count[size] = t
			total += partitions(extra-d*t, d-1, left-t, size+1) / fact[t]
		}
	}
	return total
}
func solve(limit int) float64 {
	fact[0] = 1
	for i := 1; i <= 2*limit; i++ {
		fact[i] = fact[i-1] * float64(i)
	}
	total := 0.0
	for n := 3; n <= limit; n++ {
		ways := fact[2*n-4] / fact[n-1] / fact[n-3]
		total += partitions(n-3, n-3, n, 0) * fact[n] / ways
	}
	return total
}
func main() { fmt.Printf("%.6f\n", solve(50)) }
