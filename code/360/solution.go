package main

import (
	"fmt"
	"math/bits"
)

func solve(k int) int64 {
	r := 1
	for i := 0; i < k; i++ {
		r *= 5
	}
	// Each odd sum of two squares is 1 mod 4. Enumerate odd x and even y.
	reps := make([]int16, r/2+1)
	for x := 1; x*x <= 2*r; x += 2 {
		reps[x*x/4]++
		for y := 2; x*x+y*y <= 2*r; y += 2 {
			reps[(x*x+y*y)/4] += 2
		}
	}
	count := func(t int) int {
		// Removing factors of 2 preserves the number of representations.
		t >>= bits.TrailingZeros(uint(t))
		if t%4 != 1 {
			return 0
		}
		return int(reps[t/4])
	}
	total := int64(r)
	for z := 1; z < r; z++ {
		ways := count(r-z) * count(r+z)
		if ways == 0 {
			continue
		}
		// The only shared odd prime is 5, with equal exponents.
		e := 0
		for t := z; t%5 == 0; t /= 5 {
			e++
		}
		ways = ways / ((e + 1) * (e + 1)) * (2*e + 1)
		total += 4 * int64(z) * int64(ways)
	}
	return 6 * (1 << k) * total
}
func main() { fmt.Println(solve(10)) }
