package main

import "fmt"

func solve(pairs int) int64 {
	// x = n+1. Both increasing Pell orbits have predecessor x=1.
	var a, b, prevA, prevB int64 = 2, 4, 1, 1
	var total int64
	for i := 0; i < pairs; i++ {
		total += a + b - 2
		prevA, a = a, 6*a-prevA
		prevB, b = b, 6*b-prevB
	}
	return total
}

func main() { fmt.Println(solve(20)) }
