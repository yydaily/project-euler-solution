package main

import (
	"fmt"
)

func search(x, offset, base int, steps []int) int {
	best := 1 + steps[x+offset]
	for p := base; p <= x && best > 2; p *= base {
		best = min(best, search(x/p, offset+x%p, base, steps))
	}
	return best
}
func distances(n, base int) []int {
	steps := make([]int, n+1)
	var accept uint64
	digitSum := 0
	masks := make([]uint64, n/base+1)
	for x := 1; x <= n; x++ {
		digitSum++
		var bits uint64
		for p := base; p <= x; p *= base {
			tail := x % p
			if tail >= 63 {
				break
			}
			// Each trailing zero of x corresponds to one carry from x-1.
			if tail == 0 {
				digitSum -= base - 1
			}
			bits |= masks[x/p] << tail
		}
		if x <= n/base {
			masks[x] = bits
			if x < 63 {
				masks[x] |= 1 << x
			}
		}
		if x < 63 && digitSum < base {
			accept |= 1 << x
		}
		switch {
		case x < base:
			continue
		case digitSum < base:
			steps[x] = 1
		case bits&accept != 0:
			steps[x] = 2
		default:
			// Check all remaining cuts when the small sums are inconclusive.
			best := 1 + steps[digitSum]
			for p := base; p <= x && best > 2; p *= base {
				best = min(best, search(x/p, x%p, base, steps))
			}
			steps[x] = best
		}
	}
	return steps
}
func solve(n int) int64 {
	a, b := distances(n, 10), distances(n, 3)
	var total int64
	for i := 1; i <= n; i++ {
		if a[i] == b[i] {
			total += int64(i)
		}
	}
	return total
}
func main() { fmt.Println(solve(10000000)) }
