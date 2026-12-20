package main

import (
	"fmt"
)

func solve(exponents []int64) int64 {
	first, second, third, squareSum, evenSum := int64(1), int64(1), int64(1), int64(1), int64(1)
	for _, bound := range exponents {
		var a, b, c, u, v int64
		for t := int64(1); t <= bound+1; t++ {
			a += t
			b += t * t
			c += t * t * t
			u += t * (2*t*t + 1) / 3
			v += (t*t + 1) / 2
		}
		first *= a
		second *= b
		third *= c
		squareSum *= u
		evenSum *= v
	}
	return 8*third - 14*second + 7*first + 4*(squareSum-evenSum)
}
func main() { fmt.Println(solve([]int64{6, 3, 2, 1, 1, 1, 1, 1})) }
