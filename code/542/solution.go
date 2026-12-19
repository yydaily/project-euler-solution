package main

import (
	"fmt"
	"math/bits"
)

func solve(n int64) int64 {
	var total int64
	for n >= 4 {
		var best, start int64
		top := int64(bits.Len64(uint64(n)) - 1)
		for e := top; e >= 2 && (e+1)*n > best; e-- {
			for d := int64(2); ; d++ {
				base, sum := int64(1), int64(1)
				for i := int64(0); i < e; i++ {
					if base > n/d {
						base = 0
						break
					}
					base *= d
					sum = (d-1)*sum + base
				}
				if base == 0 {
					break
				}
				scale := n / base
				if scale*sum > best {
					best = scale * sum
					start = scale * base
				}
			}
		}
		// Cancel adjacent opposite signs on a constant interval.
		if (n-start)%2 == 0 {
			if n%2 == 0 {
				total += best
			} else {
				total -= best
			}
		}
		n = start - 1
	}
	return total
}
func main() { fmt.Println(solve(100000000000000000)) }
