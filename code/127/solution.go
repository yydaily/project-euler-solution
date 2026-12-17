package main

import (
	"fmt"
	"sort"
)

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func main() {
	const limit = 120_000
	rad := make([]int, limit)
	for n := 1; n < limit; n++ {
		rad[n] = 1
	}
	for p := 2; p < limit; p++ {
		if rad[p] == 1 {
			for n := p; n < limit; n += p {
				rad[n] *= p
			}
		}
	}

	candidates := make([]int, limit/2-1)
	for i := range candidates {
		candidates[i] = i + 1
	}
	sort.Slice(candidates, func(i, j int) bool { return rad[candidates[i]] < rad[candidates[j]] })
	var total int64
	for c := 3; c < limit; c++ {
		bound := c / rad[c]
		for _, a := range candidates {
			// b > a >= 1, so rad(b) is at least 2.
			if 2*rad[a] >= bound {
				break
			}
			if 2*a < c && int64(rad[a])*int64(rad[c-a]) < int64(bound) && gcd(a, c) == 1 {
				total += int64(c)
			}
		}
	}
	fmt.Println(total)
}
