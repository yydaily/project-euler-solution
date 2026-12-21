package main

import (
	"fmt"
)

func solve(red, black int) float64 {
	if red%2 == 1 {
		return 0
	}
	redWins := 1.0
	for j := 0; j < black; j++ {
		x := float64(red + 2*j)
		redWins *= x / (x + 1)
	}
	return 1 - redWins
}

func main() {
	fmt.Printf("%.10f\n", solve(24690, 12345))
}
