package main

import (
	"fmt"
	"math"
)

func main() {
	const n = 10001
	// Rosser and Schoenfeld's upper bound for the nth prime (n >= 6).
	logN := math.Log(n)
	limit := int(math.Ceil(n * (logN + math.Log(logN))))
	root := int(math.Sqrt(float64(limit)))

	// Index i represents the odd number 2*i + 1.
	composite := make([]bool, (limit+1)/2)
	count := 1 // Count 2 separately.
	for p := 3; p <= limit; p += 2 {
		if composite[p/2] {
			continue
		}
		count++
		if count == n {
			fmt.Println(p)
			return
		}
		if p <= root {
			for multiple := p * p; multiple <= limit; multiple += 2 * p {
				composite[multiple/2] = true
			}
		}
	}
}
