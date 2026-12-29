package main

import (
	"fmt"
	"math"
)

func period(n int) int {
	root := int(math.Sqrt(float64(n)))
	m, d := root, n-root*root
	if d <= 1 {
		return d // Perfect square or period one.
	}

	// The first unchanged half-step marks the center of the period.
	for length := 2; ; length += 2 {
		nextM := (root+m)/d*d - m
		if nextM == m {
			return length
		}
		nextD := (n - nextM*nextM) / d
		if nextD == d {
			return length + 1
		}
		m, d = nextM, nextD
	}
}

func main() {
	count := 0
	for n := 2; n <= 10000; n++ {
		count += period(n) % 2
	}
	fmt.Println(count)
}
