package main

import (
	"fmt"
	"math"
)

func period(n int) int {
	root := int(math.Sqrt(float64(n)))
	firstD := n - root*root
	if firstD == 0 {
		return 0
	}

	// The first complete quotient after the integer part is (sqrt(n) + root) / firstD.
	m, d := root, firstD
	for length := 1; ; length++ {
		a := (root + m) / d
		m = a*d - m
		d = (n - m*m) / d
		if m == root && d == firstD {
			return length
		}
	}
}

func main() {
	count := 0
	for n := 2; n <= 10000; n++ {
		count += period(n) % 2
	}
	fmt.Println(count)
}
