package main

import "fmt"

func main() {
	const limit = 20_000
	count := make([]int, limit+1)
	for a := 1; 6*a*a <= limit; a++ {
		for b := a; 2*b*(2*a+b) <= limit; b++ {
			maxC := (limit/2 - a*b) / (a + b)
			for c := b; c <= maxC; c++ {
				size := 2 * (a*b + (a+b)*c)
				// The difference between consecutive layers grows by eight.
				delta := 4 * (a + b + c)
				for size <= limit {
					count[size]++
					size += delta
					delta += 8
				}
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
