package main

import (
	"fmt"
	"math"
)

func solve(n float64) int {
	h := math.Log((1 + math.Sqrt(5)) / 2)
	// Logarithm of the integral, with the leading Stirling approximation.
	value := (n+0.5)*math.Log(n) - n + 0.5*math.Log(2*math.Pi) - (n+1)*math.Log(h)
	errorBound := 2 * h / math.Sqrt(2*math.Pi*n)
	// The lower bound also pays for rounding each column down.
	low := 4 + (value+math.Log(1-2*errorBound))/h
	high := 4 + (value+1/(12*n)+math.Log(1+errorBound))/h
	if int(low) != int(high) {
		panic("bounds do not agree")
	}
	return int(low)
}
func main() { fmt.Println(solve(1234567)) }
