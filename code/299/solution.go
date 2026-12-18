package main

import (
	"fmt"
	"math"
)

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func count(limit int) int64 {
	bound := limit - 1
	var total int64
	for m := 1; m*m <= bound; m += 2 {
		last := int(math.Sqrt(float64((bound+m*m)/2))) - m
		for n := 1; n <= last; n++ {
			if gcd(m, n) != 1 {
				continue
			}
			base := m*m + 2*n*n
			cost := base + 4*m*n
			// Two orders for unequal sides, one for the symmetric case.
			total += int64(2*(bound/cost) + bound/(cost+base))
		}
	}
	return total
}

func main() { fmt.Println(count(100000000)) }
