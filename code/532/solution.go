package main

import (
	"fmt"
	"math"
)

func length(n int) float64 {
	const steps = 4096
	h := math.Asin(0.999) / steps
	ratio := 1 / math.Tan(math.Pi/float64(n))
	sum := 0.0
	for i := 0; i <= steps; i++ {
		weight := 2.0
		if i == 0 || i == steps {
			weight = 1
		} else if i%2 == 1 {
			weight = 4
		}
		sum += weight * math.Hypot(1, ratio/math.Cos(float64(i)*h))
	}
	return sum * h / 3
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
