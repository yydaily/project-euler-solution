package main

import "fmt"

func main() {
	const limit = 1_000_000
	count := make([]int, limit)
	// u = 4d - y, so n = u(4d - u) and z = 3d - u > 0.
	for u := 1; u*u < 3*limit; u++ {
		minD := u/3 + 1
		first := u * (4*minD - u)
		for n := first; n < limit; n += 4 * u {
			count[n]++
		}
	}
	answer := 0
	for _, ways := range count {
		if ways == 10 {
			answer++
		}
	}
	fmt.Println(answer)
}
