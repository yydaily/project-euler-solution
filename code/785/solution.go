package main

import (
	"fmt"
	"math"
)

func solve(n int64) int64 {
	var total int64
	for step := int64(1); step <= 19; step *= 19 {
		bound := 4 * step * n
		blocked := make([]int64, int64(math.Sqrt(float64(bound)))/step+1)
		for b := int64(1); 156*b*b < bound; b++ {
			if step == 19 && b%19 == 0 {
				continue
			}
			first := 9*b/step + 1
			last := (17*b + int64(math.Sqrt(float64(5*bound+4*b*b)))) / (5 * step)
			// a = step*k. Mark only the k sharing a prime with this b.
			w := b
			for p := int64(2); w > 1; p++ {
				if p*p > w {
					p = w
				}
				if w%p != 0 {
					continue
				}
				for k := (first + p - 1) / p * p; k <= last; k += p {
					blocked[k] = b
				}
				for w%p == 0 {
					w /= p
				}
			}
			for k := first; k <= last; k++ {
				if blocked[k] == b || (step == 1 && k%19 == 0) {
					continue
				}
				a := step * k
				scale := step
				if a%2 == 1 && b%2 == 1 {
					scale *= 4
				}
				z := 5*a*a - 34*a*b + 57*b*b
				if z > scale*n {
					continue
				}
				x, y := 4*a*b, 3*a*a-34*a*b+95*b*b
				if x <= y {
					total += (x + y + z) / scale
				}
			}
		}
	}
	return total
}
func main() { fmt.Println(solve(1000000000)) }
