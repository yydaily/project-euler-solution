package main

import (
	"fmt"
	"math"
)

func solve(limit int64) int64 {
	last := (int64(math.Sqrt(float64(4*limit-7))) - 1) / 2
	total := 1 + last*(last+1)*(last+2)/3 + last - 3
	longer := make(map[int64]bool)
	for b := int64(2); ; b++ {
		x := ((b+1)*b+1)*b + 1
		if x >= limit {
			break
		}
		for ; x < limit; x = x*b + 1 {
			// A three-digit repunit has 4x-3 = (2b+1)^2.
			r := int64(math.Sqrt(float64(4*x - 3)))
			if r*r != 4*x-3 && !longer[x] {
				longer[x] = true
				total += x
			}
		}
	}
	return total
}
func main() { fmt.Println(solve(1000000000000)) }
