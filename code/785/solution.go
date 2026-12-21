package main

import (
	"fmt"
)

func gcd(a, b int64) int64 {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}
func solve(n int64) int64 {
	var total int64
	for step := int64(1); step <= 19; step *= 19 {
		bound := 4 * step * n
		for b := int64(1); 81*b*b <= bound; b++ {
			for a := (9*b/step + 1) * step; ; a += step {
				z := 5*a*a - 34*a*b + 57*b*b
				if z > bound {
					break
				}
				if step == 1 && a%19 == 0 {
					continue
				}
				scale := step
				if a%2 == 1 && b%2 == 1 {
					scale *= 4
				}
				if z > scale*n {
					continue
				}
				x, y := 4*a*b, 3*a*a-34*a*b+95*b*b
				if x <= y && gcd(a, b) == 1 {
					total += (x + y + z) / scale
				}
			}
		}
	}
	return total
}
func main() { fmt.Println(solve(1000000000)) }
