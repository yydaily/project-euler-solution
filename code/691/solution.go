package main

import (
	"fmt"
	"math/bits"
)

func solve(n int) int64 {
	capacity := 2*n + 1
	length, link, occ := make([]int32, capacity), make([]int32, capacity), make([]int32, capacity)
	zero, one := make([]int32, capacity), make([]int32, capacity)
	last, size := int32(1), int32(1)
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
		size++
		cur := size
		length[cur] = length[last] + 1
		occ[cur] = 1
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
	// Reuse transitions for child counts and a leaf queue.
	clear(zero)
	best := make([]int32, n+1)
	for i := int32(2); i <= size; i++ {
		zero[link[i]]++
	}
	tail := 0
	for i := int32(2); i <= size; i++ {
		if zero[i] == 0 {
			one[tail] = i
			tail++
		}
	}
	for i := 0; i < tail; i++ {
		v := one[i]
		p := link[v]
		best[occ[v]] = max(best[occ[v]], length[v])
		occ[p] += occ[v]
		zero[p]--
		if zero[p] == 0 && p != 1 {
			one[tail] = p
			tail++
		}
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
