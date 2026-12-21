package main

import (
	"fmt"
	"math"
)

func logMean(n int) float64 {
	if n == 0 {
		return math.Log(192) / 4
	}
	t := 1
	for t <= n {
		t *= 2
	}
	b, q := float64(int64(1)<<n), float64(int64(1)<<(t-n))
	logProduct := math.Log(q) + 3*math.Log(q-1) + 3*math.Log(b-1)
	if q == 2 {
		return (logProduct + math.Log(2*(b-1))) / 10
	}
	return (logProduct + math.Log(b-1) + math.Log(q-2) - math.Log(q-1)) / 12
}

func solve() float64 {
	sum := 0.0
	for n := 0; n <= 50; n++ {
		sum += logMean(n)
	}
	return math.Exp(sum / 51)
}

func main() {
	fmt.Printf("%.6f\n", solve())
}
