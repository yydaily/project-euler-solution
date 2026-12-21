package main

import (
	"fmt"
	"math"
)

func root(n int64) int64 {
	r := int64(math.Sqrt(float64(n)))
	if r*r > n {
		r--
	}
	if (r+1)*(r+1) <= n {
		r++
	}
	return r
}

func solve(n int64) int64 {
	total := 2 * root(n)
	for y := int64(1); 163*y*y <= 4*n; y++ {
		r := root(4*n - 163*y*y)
		total += 2 * (r + 1 - (r+y)%2)
	}
	return total
}

func main() {
	fmt.Println(solve(10000000000000000))
}
