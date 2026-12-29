package main

import "fmt"

func main() {
	const limit = 1_000_000
	// n is 0 or 3 modulo 4, so n / 2 uniquely identifies it.
	count := make([]byte, limit/2)
	// u = 4d - y, so n = u(4d - u) and z = 3d - u > 0.
	for u := 1; u*u < 3*limit; u++ {
		minD := u/3 + 1
		first := u * (4*minD - u)
		for i := first / 2; i < limit/2; i += 2 * u {
			if count[i] < 11 {
				count[i]++
			}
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
