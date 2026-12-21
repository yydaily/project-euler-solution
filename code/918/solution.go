package main

import (
	"fmt"
)

func solve(n int64) int64 {
	m := (n + 1) / 2
	bit := int64(1)
	for bit <= m/2 {
		bit *= 2
	}
	a, b := int64(1), int64(2)
	for bit /= 2; bit > 0; bit /= 2 {
		if m&bit != 0 {
			a, b = a-3*b, 2*b
		} else {
			a, b = 2*a, a-3*b
		}
	}
	if n%2 == 1 {
		return 4 - 3*a
	}
	return 4 - a
}

func main() {
	fmt.Println(solve(1000000000000))
}
