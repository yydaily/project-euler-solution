package main

import (
	"fmt"
	"math"
)

func solve(n int) int64 {
	root := int(math.Sqrt(float64(n)))
	cost := make([][28]int, root+1)
	for p := 2; p <= root; p++ {
		if cost[p][1] != 0 {
			continue
		}
		for i := p + p; i <= root; i += p {
			cost[i][1] = -1
		}
		power, e := 1, 0
		// The factorial gains 1+v_p(j) copies of p at j*p.
		for j := 1; power <= n/p; j++ {
			t := j
			for power <= n/p {
				power *= p
				e++
				cost[p][e] = j * p
				if t%p != 0 {
					break
				}
				t /= p
			}
		}
	}
	var total int64
	const block = 1 << 18
	remaining, need := make([]int, block), make([]int, block)
	for lo := 2; lo <= n; lo += block {
		size := min(block, n-lo+1)
		for i := 0; i < size; i++ {
			remaining[i] = lo + i
			need[i] = 0
		}
		for p := 2; p <= root; p++ {
			if cost[p][1] < 0 {
				continue
			}
			for i := (p - lo%p) % p; i < size; i += p {
				t, e := remaining[i]/p, 1
				for t%p == 0 {
					t /= p
					e++
				}
				remaining[i] = t
				need[i] = max(need[i], cost[p][e])
			}
		}
		for i := 0; i < size; i++ {
			total += int64(max(remaining[i], need[i]))
		}
	}
	return total
}
func main() { fmt.Println(solve(100000000)) }
