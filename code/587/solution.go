package main

import (
	"fmt"
	"math"
)

func ratio(n int) float64 {
	x := float64(n)
	y := 1 / (x + 1 + math.Sqrt(2*x))
	t := 1 - x*y
	return (y + t - math.Asin(t)) / (2 - math.Pi/2)
}

func solve(target float64) int {
	lo, hi := 0, 1
	for ratio(hi) >= target {
		hi *= 2
	}
	for hi-lo > 1 {
		mid := lo + (hi-lo)/2
		if ratio(mid) < target {
			hi = mid
		} else {
			lo = mid
		}
	}
	return hi
}
func main() { fmt.Println(solve(0.001)) }
