package main

import (
	"fmt"
	"math"
	"math/bits"
)

func correction(x float64) float64 {
	y := 1 / x
	z := y * y
	return y/2 - z/12 + z*z/120 - z*z*z/252
}
func harmonic(n int64) float64 {
	m := min(n, 128)
	total := 0.0
	for i := int64(1); i <= m; i++ {
		total += 1 / float64(i)
	}
	return total + math.Log(float64(n)/float64(m)) + correction(float64(n)) - correction(float64(m))
}
func difference(n int64) float64 {
	depth := int64(bits.Len64(uint64(n)))
	balanced := float64(depth*(n+1)-(1<<depth)+1) / float64(n)
	randomised := 2*float64(n+1)*harmonic(n)/float64(n) - 3
	return randomised - balanced
}
func main() { fmt.Printf("%.8f\n", difference(10000000000)) }
