package main

import (
	"fmt"
)

func seat(n, position int64) int64 {
	b, f := int64(1), int64(2)
	for f < n {
		b, f = f, f+b
	}
	r := n - position
	var z int64
	for j := (r + 1) / 2; j > 0; j /= 2 {
		if j%2 == 1 {
			z = (z + b) % n
		}
		b = (b + b) % n
	}
	if r%2 == 1 {
		return z
	}
	return n - z
}
func main() { fmt.Println(seat(99194853094755497, 10000000000000000)) }
