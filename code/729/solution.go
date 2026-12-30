package main

import (
	"fmt"
	"math"
)

func solve(limit int) float64 {
	// Duval's enumeration, with 0 denoting the positive inverse.
	word := make([]int, limit)
	size := 1
	// Consecutive Lyndon words often share a long prefix.
	x := 0.0
	total, err := 0.0, 0.0
	for size > 0 {
		if size > 1 {
			for {
				old := x
				for j := size - 1; j >= 0; j-- {
					root := math.Sqrt(x*x + 4)
					if word[j] != 0 {
						root = -root
					}
					x = (x + root) * 0.5
				}
				if math.Abs(x-old) < 1e-14 {
					break
				}
			}
			term := 2*float64(size)*x - err
			updated := total + term
			err = (updated - total) - term
			total = updated
		}
		for i := size; i < limit; i++ {
			word[i] = word[i-size]
		}
		size = limit
		for size > 0 && word[size-1] == 1 {
			size--
		}
		if size > 0 {
			word[size-1] = 1
		}
	}
	return total
}
func main() { fmt.Printf("%.4f\n", solve(25)) }
