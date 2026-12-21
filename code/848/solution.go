package main

import (
	"fmt"
)

func ceilingBlock(x int64) int64 {
	b := int64(3)
	for b < x {
		b *= 2
	}
	return b
}

func probability(m, n int64) float64 {
	x, y := float64(m), float64(n)
	if m == 1 {
		return 1
	}
	if n == 1 {
		return 1 / x
	}
	if m == 2 {
		return 1 - 0.5/y
	}
	if n == 2 {
		return 1.5 / x
	}
	if m > ceilingBlock(n) {
		b := float64(ceilingBlock(n))
		return b / x * (1 - b/(3*y))
	}
	a := float64(ceilingBlock(m))
	return 1 - a/y*(3-a/x)/6
}

func solve() string {
	total := 0.0
	m := int64(1)
	for i := 0; i <= 20; i++ {
		n := int64(1)
		for j := 0; j <= 20; j++ {
			total += probability(m, n)
			n *= 5
		}
		m *= 7
	}
	return fmt.Sprintf("%.8f", total)
}

func main() {
	fmt.Println(solve())
}
