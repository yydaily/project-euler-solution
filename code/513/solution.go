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
				// Write each lower bound as s >= max(base, u*r/v).
				small := 3*p*p <= q*q
				for swap := int64(0); swap <= 1; swap++ {
					base := q + swap
					u, v, start := 3*p-q, q-p, int64(1)
					if swap == 1 {
						if !small {
							break
						}
						u, v, start = 3*p+q, q+p, p+1
					} else if small {
						u, v = q, p
					}
					first := max(start, (q*base-limit+p-1)/p)
					first += (-first) & (stride - 1)
					last := limit * v / (q*u - p*v)
					for r := first; r <= last; r += stride {
						end := (limit + p*r) / q
						if swap == 1 {
							end = min(end, q*r/p)
						}
						lo := max(base, (u*r+v-1)/v)
						lo += (r - lo) & (step - 1)
						if lo <= end {
							ways += (end-lo)/step + 1
						}
					}
				}
			}
		}
		total += mu[d] * ways
	}
	return total
}
func main() { fmt.Println(solve(100000)) }
