package main

import (
	"fmt"
	"math"
)

func solve(target int) int64 {
	limit := int(math.Sqrt(1e15 - 1))
	composite := make([]bool, limit/2+1)
	composite[0] = true
	for p := 3; p*p <= limit; p += 2 {
		if composite[p/2] {
			continue
		}
		for j := p * p; j <= limit; j += 2 * p {
			composite[j/2] = true
		}
	}
	var total int64
	for p := int64(3); p <= int64(limit); p += 2 {
		if composite[p/2] {
			continue
		}
		square, rev := p*p, int64(0)
		for v := square; v > 0; v /= 10 {
			rev = rev*10 + v%10
		}
		if rev == square || rev%10 != 1 && rev%10 != 9 {
			continue
		}
		q := int64(math.Sqrt(float64(rev)))
		if q*q == rev && !composite[q/2] {
			total += square
			target--
			if target == 0 {
				return total
			}
		}
	}
	panic("Increase square bound")
}

func main() {
	fmt.Println(solve(50))
}
