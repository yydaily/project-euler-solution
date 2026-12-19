package main

import (
	"fmt"
	"math"
)

func triples(n int64) int64 {
	var total int64
	for x := int64(1); 3*x*x <= n; x += 2 {
		remaining := n - x*x
		z := int64(math.Sqrt(float64(remaining-x*x))) | 1
		for y := x; y <= z; y += 2 {
			target := remaining - y*y
			for z >= y && z*z > target {
				z -= 2
			}
			if z < y {
				break
			}
			if z*z == target {
				switch {
				case x == z:
					total++
				case x == y || y == z:
					total += 3
				default:
					total += 6
				}
			}
		}
	}
	return total
}
func solve(n int64) int64 {
	m, k := 8*n+3, 0
	for m%9 == 0 {
		m /= 9
		k++
	}
	count := triples(m)
	// Lift solutions with at least one coordinate prime to 3.
	primitive := count * [3]int64{3, 4, 2}[m%3]
	for i := 0; i < k; i++ {
		count += primitive
		primitive *= 3
	}
	return count
}
func main() { fmt.Println(solve(17526e9)) }
