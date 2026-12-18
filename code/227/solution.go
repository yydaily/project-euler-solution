package main

import (
	"fmt"
	"math"
)

func expectation(players int) float64 {
	half := float64(players / 2)
	// The bounded root of r^2 + 10r + 1 = 0 gives the boundary correction.
	power := math.Pow(-1/(5+math.Sqrt(24)), half)
	correction := 3 * float64(players) / math.Sqrt(96) * (1 - power) / (1 + power)
	return 1.5*half*half + correction
}

func main() { fmt.Printf("%.6f\n", expectation(100)) }
