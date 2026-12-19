package main

import (
	"fmt"
)

func solve(n int64) int64 {
	mu := make([]int64, n+1)
	mu[1] = 1
	var total int64
	for d := int64(1); d <= n/2; d++ {
		if mu[d] == 0 {
			continue
		}
		for j := 2 * d; j <= n; j += d {
			mu[j] -= mu[d]
		}
		limit := n / d
		bound := 3 * limit / 2
		var ways int64
		for q := int64(2); q*q <= bound; q++ {
			for p := int64(1); p < q; p++ {
				step, stride := int64(1), int64(1)
				if d&1 != 0 && (p|q)&1 != 0 {
					step = 2
				}
				if d&1 != 0 && (p+q)&1 != 0 {
					stride = 2
				}
				for r := stride; r <= bound/q; r += stride {
					end := (limit + p*r) / q
					// The first denominator is the smaller one (including ties).
					lo := max(q, (q*r+p-1)/p, ((3*p-q)*r+q-p-1)/(q-p))
					lo += (r - lo) & (step - 1)
					if lo <= end {
						ways += (end-lo)/step + 1
					}
					// Swapped denominators flip the side difference.
					lo = max(q+1, ((3*p+q)*r+q+p-1)/(q+p))
					lo += (r - lo) & (step - 1)
					hi := min(end, q*r/p)
					if lo <= hi {
						ways += (hi-lo)/step + 1
					}
				}
			}
		}
		total += mu[d] * ways
	}
	return total
}
func main() { fmt.Println(solve(100000)) }
