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

	var candidates []int
	for x := 1; x < limit; x++ {
		r := int64(rad[x])
		if 2*r*(r+1) < limit {
			candidates = append(candidates, x)
		}
	}
	sort.Slice(candidates, func(i, j int) bool { return rad[candidates[i]] < rad[candidates[j]] })
	var total int64
	for c := 3; c < limit; c++ {
		bound := c / rad[c]
		if bound <= 2 {
			continue
		}
		for _, x := range candidates {
			// Choose x by its smaller radical, not its numerical value.
			r := rad[x]
			if r*(r+1) >= bound {
				break
			}
			if x >= c {
				continue
			}
			s := rad[c-x]
			if r < s && int64(r)*int64(s) < int64(bound) && gcd(x, c) == 1 {
				total += int64(c)
			}
		}
	}
	fmt.Println(total)
}
