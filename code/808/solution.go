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
	for scale := int64(10); scale <= int64(limit); scale *= 10 {
		for _, lead := range []int64{1, 9} {
			first := scale + 1
			if lead == 9 {
				first = 3*scale + 1
			}
			stop := (lead + 1) * scale * scale
			for p := first; p*p < stop; p += 2 {
				if composite[p/2] {
					continue
				}
				square, rev := p*p, int64(0)
				for v := square; v > 0; v /= 10 {
					rev = rev*10 + v%10
				}
				if rev == square {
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
		}
	}
	panic("Increase square bound")
}

func main() {
	fmt.Println(solve(50))
}
