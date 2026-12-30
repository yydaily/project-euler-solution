package main

import (
	"fmt"
	"math/bits"
)

func solve(n int) int64 {
	capacity := 2*n + 1
	length, link := make([]int32, capacity), make([]int32, capacity)
	zero, one := make([]int32, capacity), make([]int32, capacity)
	last, size := int32(1), int32(n+1)
	rem := 0
	for i := 0; i < n; i++ {
		rem += 9227465
		bit := bits.OnesCount(uint(i)) & 1
		if rem >= 14930352 {
			rem -= 14930352
			bit ^= 1
		}
		edge := zero
		if bit != 0 {
			edge = one
		}
		p := last
		cur := int32(i + 2)
		length[cur] = length[last] + 1
		for p != 0 && edge[p] == 0 {
			edge[p] = cur
			p = link[p]
		}
		if p == 0 {
			link[cur] = 1
		} else {
			q := edge[p]
			if length[p]+1 == length[q] {
				link[cur] = q
			} else {
				size++
				clone := size
				length[clone] = length[p] + 1
				link[clone] = link[q]
				zero[clone], one[clone] = zero[q], one[q]
				for p != 0 && edge[p] == q {
					edge[p] = clone
					p = link[p]
				}
				link[cur], link[q] = clone, clone
			}
		}
		last = cur
	}
	// Prefix states are 2..n+1. All subsequent states are clones.
	degree, occ := zero, one
	clear(degree)
	clear(occ)
	for i := int32(2); i <= size; i++ {
		degree[link[i]]++
		if i <= int32(n+1) {
			occ[i] = 1
		}
	}
	for i := int32(2); i <= size; i++ {
		for v := i; v != 1 && degree[v] == 0; {
			degree[v] = -1
			p := link[v]
			occ[p] += occ[v]
			degree[p]--
			v = p
		}
	}
	best := degree[:n+1]
	clear(best)
	for v := int32(2); v <= size; v++ {
		best[occ[v]] = max(best[occ[v]], length[v])
	}
	var ans int64
	var longest int32
	for i := n; i > 0; i-- {
		longest = max(longest, best[i])
		ans += int64(longest)
	}
	return ans
}
func main() { fmt.Println(solve(5000000)) }
