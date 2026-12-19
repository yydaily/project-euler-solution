package main

import (
	"fmt"
	"math"
)

var length, count [51]int
var fact [101]float64

func area(size int) float64 {
	lo, hi := 0.0, 1/float64(length[0])
	angle := float64(count[0]) * math.Pi / 2
	for i := 1; i < size; i++ {
		angle += float64(count[i]) * math.Asin(float64(length[i])*hi)
	}
	outside := angle < math.Pi
	if outside {
		count[0] = -count[0]
	}
	// The major arc, when present, contributes with the opposite sign.
	for it := 0; it < 44; it++ {
		x := (lo + hi) / 2
		angle = 0
		for i := 0; i < size; i++ {
			angle += float64(count[i]) * math.Asin(float64(length[i])*x)
		}
		if outside && angle > 0 || !outside && angle < math.Pi {
			lo = x
		} else {
			hi = x
		}
	}
	x, value := (lo+hi)/2, 0.0
	for i := 0; i < size; i++ {
		y := float64(length[i]) * x
		value += float64(count[i]*length[i]) * math.Sqrt(max(0.0, 1-y*y))
	}
	if outside {
		count[0] = -count[0]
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
