package main

import (
	"fmt"
	"math"
)

func volume(height, speed, gravity float64) float64 {
	scale := speed * speed / gravity
	peak := height + scale/2
	return math.Pi * scale * peak * peak
}

func main() { fmt.Printf("%.4f\n", volume(100, 20, 9.81)) }
