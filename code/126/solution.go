package main

import "fmt"

func main() {
	const limit = 20_000
	count := make([]int, limit+1)
	for a := 1; 6*a*a <= limit; a++ {
		for b := a; 2*b*(2*a+b) <= limit; b++ {
			first, delta := 2*b*(2*a+b), 4*(a+2*b)
			step := 2 * (a + b)
			for first <= limit {
				// With the layer fixed, increase c from b in unit steps.
				for size := first; size <= limit; size += step {
					count[size]++
				}
				first += delta
				delta += 8
				step += 4
			}
		}
	}
	for n := 2; n <= limit; n += 2 {
		if count[n] == 1000 {
			fmt.Println(n)
			return
		}
	}
	panic("Increase the layer limit")
}
