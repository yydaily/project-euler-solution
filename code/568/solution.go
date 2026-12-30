package main

import (
	"fmt"
	"math"
)

func harmonic(n int) float64 {
	if n < 100 {
		h := 0.0
		for i := 1; i <= n; i++ {
			h += 1 / float64(i)
		}
		return h
	}
	x := 1 / float64(n)
	return math.Log(float64(n)) + 0.57721566490153286 + x/2 - x*x/12 + x*x*x*x/120
}

func leading(n int) int {
	if n <= 12 {
		var num, den int64 = 0, 1
		for i := int64(1); i <= int64(n); i++ {
			num, den = num*i+den, den*i
		}
		den <<= n
		digits := 0
		for digits < 1000000 {
			num *= 10
			digits = 10*digits + int(num/den)
			num %= den
		}
		return digits
	}
	part := float64(int64(n)*301029995%1000000000)/1e9 + float64(n)*6.639811952137389e-10
	exponent := math.Log10(harmonic(n)) - part
	return int(math.Pow(10, 6+exponent-math.Floor(exponent)))
}
func main() { fmt.Println(leading(123456789)) }
