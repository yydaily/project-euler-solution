package main

import "fmt"

func solve(k int) int64 {
	r := 1
	for i := 0; i < k; i++ {
		r *= 5
	}
	// Count representations with x > 0 and y >= 0.
	reps := make([]int16, 2*r+1)
	for x := 1; x*x <= 2*r; x++ {
		for y := 0; x*x+y*y <= 2*r; y++ {
			reps[x*x+y*y]++
		}
	}
	total := int64(r)
	for z := 1; z < r; z++ {
		ways := int(reps[r-z]) * int(reps[r+z])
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
