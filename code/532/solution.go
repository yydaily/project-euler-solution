package main

import (
	"fmt"
	"math"
)

func length(n int) float64 {
	const r = 0.999
	c := 1 / math.Tan(math.Pi/float64(n))
	v := r / math.Sqrt(1+c*c-r*r)
	return math.Atan(v) + c*math.Atanh(c*v)
}
func solve() float64 {
	lo, hi := 2, 4
	for length(hi) <= 1000 {
		hi *= 2
	}
	for hi-lo > 1 {
		mid := (lo + hi) / 2
		if length(mid) > 1000 {
			hi = mid
		} else {
			lo = mid
		}
	}
	return float64(hi) * length(hi)
}
func main() { fmt.Printf("%.2f\n", solve()) }
